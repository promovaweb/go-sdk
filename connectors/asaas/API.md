# Referência Completa de API — `github.com/promovaweb/go-sdk/connectors/asaas`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 4 pacote(s), 358 tipo(s), 46 função(ões), 471 método(s), 8 constante(s), 38 variável(is)

## Pacote `asaas`

```go
import "github.com/promovaweb/go-sdk/connectors/asaas"
```

Package asaas provides a typed Go client for the Asaas HTTP API
(v3), using only the Go standard library.

# Getting Started

Construct a [Client] with [NewClient] or [NewClientFromEnv]. Pass
[WithEnvironment](Sandbox) while testing and [WithApplicationName] to
identify your application in the User-Agent header (required by Asaas for
accounts created since 2024-06-13):

	client, err := asaas.NewClient(
		asaas.WithEnvironment(asaas.Sandbox),
		asaas.WithAuth(asaas.APIKeyAuth(asaas.NewSecret(apiKey))),
		asaas.WithApplicationName("my-app/1.0"),
	)

# Authentication

Asaas authenticates requests with an API key sent in the access_token header
via [APIKeyAuth]. Credentials are wrapped in [Secret] so they are redacted
from fmt, slog, JSON, and text output.

# Retries and Concurrency

Because the Asaas API has no idempotency key, only safe read-only requests
(GET, HEAD, OPTIONS) are retried automatically on transient errors. Mutating
requests (POST, PUT, PATCH, DELETE) never retry automatically. Use
[WithMaxConcurrentGETs]([DefaultMaxConcurrentGETs]) to enforce the
documented 50 concurrent GET request ceiling on the client side.

# Money and Dates

Monetary amounts use [Money] (exact integer minor units, defaulting to [BRL],
never float64). Calendar dates without time use [Date] (strict YYYY-MM-DD).

# Webhooks

Asaas authenticates webhooks with a static token in the asaas-access-token
header. Use [NewWebhookVerifier] to verify requests in constant time and
decode [WebhookEvent] payloads.

# Concurrency

A [Client] and its resource services (such as [CustomersService]) are safe
for concurrent use by multiple goroutines once constructed.

### Constantes

- `AccessTokenHeader` = `"access_token"`: AccessTokenHeader is the HTTP request header used by the Asaas API to carry
- `DefaultDownloadMaxBytes` (`int64`) = `50 << 20`: DefaultDownloadMaxBytes is the default download size ceiling (50 MiB) when
- `DefaultMaxConcurrentGETs` = `50`: DefaultMaxConcurrentGETs is the documented Asaas limit of simultaneous
- `DefaultMaxPages` = `10000`: DefaultMaxPages is the default safety cap on pages fetched in a single
- `DefaultMaxWebhookBodyBytes` (`int64`) = `1 << 20`: DefaultMaxWebhookBodyBytes caps webhook payloads read by
- `MaxListLimit` = `100`: MaxListLimit is the maximum number of items per page accepted by Asaas
- `Version` = `"0.2.4"`: Version is the semantic version of the asaas module.
- `WebhookTokenHeader` = `"asaas-access-token"`: WebhookTokenHeader is the HTTP header carrying the static authentication

### Variáveis e Erros

- `ErrAmbiguousFileSource`: ErrAmbiguousFileSource is returned when an [UploadFile] sets both Open and Reader.
- `ErrBadRequest`: ErrBadRequest matches HTTP 400 Bad Request responses.
- `ErrConflict`: ErrConflict matches HTTP 409 Conflict responses.
- `ErrCurrencyMismatch`: ErrCurrencyMismatch is returned when an operation combines two values
- `ErrEmptyDate`: ErrEmptyDate is returned by [ParseDate] for empty text, so callers can
- `ErrEnvironmentMismatch`: ErrEnvironmentMismatch is returned by [NewClient] when an API key carries
- `ErrFileExists`: ErrFileExists is returned when a target file already exists and overwrite
- `ErrFileTooLarge`: ErrFileTooLarge is returned when the server declares or sends more bytes
- `ErrForbidden`: ErrForbidden matches HTTP 403 Forbidden responses.
- `ErrInvalidAmount`: ErrInvalidAmount is returned when a decimal amount cannot be parsed.
- `ErrInvalidContentType`: ErrInvalidContentType is returned when an explicit part Content-Type is
- `ErrInvalidDate`: ErrInvalidDate is returned when text or components are not a real
- `ErrInvalidDecimal`: ErrInvalidDecimal is returned when text is not a valid exact decimal.
- `ErrInvalidFieldName`: ErrInvalidFieldName is returned when a form field name is empty or
- `ErrInvalidFileName`: ErrInvalidFileName is returned when a file name is empty or becomes empty
- `ErrInvalidSplit`: ErrInvalidSplit is returned when a split count is not positive.
- `ErrInvalidWebhookToken`: ErrInvalidWebhookToken is returned identically when the asaas-access-token
- `ErrMissingCredentials`: ErrMissingCredentials is returned by [NewClientFromEnv] when neither
- `ErrMissingFileSource`: ErrMissingFileSource is returned when an [UploadFile] sets neither Open nor Reader.
- `ErrNilLocation`: ErrNilLocation is returned when a conversion needs a location and gets nil.
- `ErrNoContent`: ErrNoContent is returned when the server responds with HTTP 204 No
- `ErrNoProgress`: ErrNoProgress is returned by list iterators when the server reports
- `ErrNotFound`: ErrNotFound matches HTTP 404 Not Found responses.
- `ErrOverflow`: ErrOverflow is returned when an amount or result does not fit in int64
- `ErrRateLimited`: ErrRateLimited matches HTTP 429 Too Many Requests responses.
- `ErrResponseTooLarge`: ErrResponseTooLarge is returned when a response body exceeds the configured
- `ErrSandboxOnly`: ErrSandboxOnly is returned locally when a [SandboxService] method is
- `ErrServer`: ErrServer matches HTTP 5xx server error responses.
- `ErrSizeMismatch`: ErrSizeMismatch is returned when a file stream yields a different byte
- `ErrTooManyDecimals`: ErrTooManyDecimals is returned when an amount has more non-zero decimal
- `ErrTooManyPages`: ErrTooManyPages is returned by list iterators when iteration reaches
- `ErrTruncatedResponse`: ErrTruncatedResponse is returned when the stream ends before delivering
- `ErrUnauthorized`: ErrUnauthorized matches HTTP 401 Unauthorized responses.
- `ErrUnexpectedPartialContent`: ErrUnexpectedPartialContent is returned when the server responds with
- `ErrUnknownCurrency`: ErrUnknownCurrency is returned when a currency code is not supported.
- `ErrUnsafeFilename`: ErrUnsafeFilename is returned when a filename from Content-Disposition
- `ErrWebhookBodyTooLarge`: ErrWebhookBodyTooLarge is returned when a webhook payload exceeds the
- `ErrWebhookPayloadMissing`: ErrWebhookPayloadMissing is returned by typed [WebhookEvent] decoders when

### Funções

```go
func FilenameFromHeader(h http.Header) (string, error)
```

- **Parâmetros:** `h http.Header`
- **Retornos:** `string`, `error`

FilenameFromHeader parses the filename parameter (including RFC 5987
filename*) from a Content-Disposition header and validates it with
[ValidateFilename].

```go
func ValidateFilename(name string) (string, error)
```

- **Parâmetros:** `name string`
- **Retornos:** `string`, `error`

ValidateFilename verifies that name is a single, safe base filename with no
leading dot, path traversal, directory separators, drive letters, control
characters, trailing dots or spaces, or Windows reserved device names.

### Tipos

#### `type APIError` (struct)

```go
type APIError struct {
	// StatusCode is the HTTP status code returned by the server.
	StatusCode int
	// Code is the machine-readable error code parsed from the response body, if
	// any.
	Code string
	// Message is the human-readable error message parsed from the response body,
	// if any. Note: this raw field is kept intact as returned by the API and may
	// echo sensitive input; use [*APIError.Error] for safe logging.
	Message string
	// Errors holds individual error items parsed from a multi-error response
	// payload, when present. Note: item descriptions are kept intact as returned
	// by the API and may echo sensitive input; use [*APIError.Error] for safe
	// logging.
	Errors []ErrorItem
	// RequestID is the server-assigned request identifier from response headers,
	// if present.
	RequestID string
	// RetryAfter is the parsed Retry-After duration, when provided by the server.
	RetryAfter time.Duration
	// RateLimit holds quota metadata parsed from RateLimit-* response headers.
	RateLimit RateLimit
	// Header is a cloned copy of the response headers with Set-Cookie removed.
	Header http.Header
	// Body holds up to 64 KiB of the raw response body for inspection.
	Body []byte
}
```

APIError represents an HTTP error response returned by the Asaas API.

**Campos:**

- `StatusCode` (`int`): StatusCode is the HTTP status code returned by the server.
- `Code` (`string`): Code is the machine-readable error code parsed from the response body, if
- `Message` (`string`): Message is the human-readable error message parsed from the response body,
- `Errors` (`[]ErrorItem`): Errors holds individual error items parsed from a multi-error response
- `RequestID` (`string`): RequestID is the server-assigned request identifier from response headers,
- `RetryAfter` (`time.Duration`): RetryAfter is the parsed Retry-After duration, when provided by the server.
- `RateLimit` (`RateLimit`): RateLimit holds quota metadata parsed from RateLimit-* response headers.
- `Header` (`http.Header`): Header is a cloned copy of the response headers with Set-Cookie removed.
- `Body` (`[]byte`): Body holds up to 64 KiB of the raw response body for inspection.

**Métodos:**

```go
func (e *APIError) Error() string
```

- **Retornos:** `string`

Error implements the error interface. It formats status, code, message or
item summaries, and request ID with bounded length and without exposing the
raw response body or credentials.

```go
func (e *APIError) HasCode(code string) bool
```

- **Parâmetros:** `code string`
- **Retornos:** `bool`

HasCode reports whether code matches [APIError.Code] or the [ErrorItem.Code]
of any entry in [APIError.Errors]. It returns false when e is nil or code is
empty.

```go
func (e *APIError) Is(target error) bool
```

- **Parâmetros:** `target error`
- **Retornos:** `bool`

Is reports whether target matches the sentinel error corresponding to
[APIError.StatusCode].

#### `type Account` (struct)

```go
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
```

Account represents an Asaas subaccount returned by /v3/accounts.
When returned from [AccountsService.Create], [Account.AccessToken] carries
the one-time API key in `AccessToken.APIKey` ([Secret]); store it with
`Reveal()` immediately because Asaas never returns it again.

**Campos:**

- `Object` (`string`) — tag ``json:"object"``: Object is the Asaas resource type ("account").
- `ID` (`string`) — tag ``json:"id"``: ID is the unique subaccount identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the account holder name.
- `Email` (`string`) — tag ``json:"email"``: Email is the account primary email.
- `LoginEmail` (`string`) — tag ``json:"loginEmail"``: LoginEmail is the login email, if different from Email.
- `Phone` (`string`) — tag ``json:"phone"``: Phone is the landline phone number.
- `MobilePhone` (`string`) — tag ``json:"mobilePhone"``: MobilePhone is the mobile phone number.
- `Address` (`string`) — tag ``json:"address"``: Address is the street address.
- `AddressNumber` (`string`) — tag ``json:"addressNumber"``: AddressNumber is the street number.
- `Complement` (`string`) — tag ``json:"complement"``: Complement is the address complement.
- `Province` (`string`) — tag ``json:"province"``: Province is the neighborhood.
- `PostalCode` (`string`) — tag ``json:"postalCode"``: PostalCode is the postal code (CEP).
- `CPFCNPJ` (`string`) — tag ``json:"cpfCnpj"``: CPFCNPJ is the CPF or CNPJ document number.
- `BirthDate` (`Date`) — tag ``json:"birthDate"``: BirthDate is the holder birth date (YYYY-MM-DD).
- `PersonType` (`PersonType`) — tag ``json:"personType"``: PersonType is FISICA or JURIDICA.
- `CompanyType` (`string`) — tag ``json:"companyType"``: CompanyType is the legal company type (MEI, LIMITED, INDIVIDUAL, ASSOCIATION).
- `City` (`int`) — tag ``json:"city"``: City is the Asaas numeric city identifier.
- `State` (`string`) — tag ``json:"state"``: State is the two-letter state abbreviation.
- `Country` (`string`) — tag ``json:"country"``: Country is the country name.
- `TradingName` (`string`) — tag ``json:"tradingName"``: TradingName is the business trading name.
- `Site` (`string`) — tag ``json:"site"``: Site is the business website URL.
- `TaxRegime` (`string`) — tag ``json:"taxRegime"``: TaxRegime is the tax regime code.
- `WalletID` (`string`) — tag ``json:"walletId"``: WalletID is the subaccount's wallet identifier for splits and transfers.
- `AccountNumber` (`*AccountNumber`) — tag ``json:"accountNumber"``: AccountNumber holds the subaccount's Asaas agency and account numbers.
- `CommercialInfoExpiration` (`*CommercialInfoExpiration`) — tag ``json:"commercialInfoExpiration"``: CommercialInfoExpiration holds commercial data expiration metadata.
- `AccessToken` (`*AccountAccessToken`) — tag ``json:"accessToken,omitempty"``: AccessToken holds the initial one-time API key returned only on Create.

#### `type AccountAccessToken` (struct)

```go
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
```

AccountAccessToken represents an API access token belonging to a subaccount.
When returned from [AccountsService.Create] or
[AccountsService.CreateAccessToken], [AccountAccessToken.APIKey] contains
the one-time API key wrapped in [Secret]. Asaas displays the key only once:
persist it immediately using `token.APIKey.Reveal()` into a secure vault.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the unique access token identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the display name of the access token.
- `APIKey` (`Secret`) — tag ``json:"apiKey,omitempty"``: APIKey holds the one-time API key wrapped in [Secret]. Call Reveal() once
- `Enabled` (`bool`) — tag ``json:"enabled"``: Enabled reports whether the token is active.
- `DateCreated` (`string`) — tag ``json:"dateCreated"``: DateCreated is the creation timestamp.
- `ExpirationDate` (`string`) — tag ``json:"expirationDate"``: ExpirationDate is the optional expiration timestamp.
- `ProjectedExpirationDateByLackOfUse` (`Date`) — tag ``json:"projectedExpirationDateByLackOfUse"``: ProjectedExpirationDateByLackOfUse is the inactivity expiration date (YYYY-MM-DD).
- `DisabledReason` (`string`) — tag ``json:"disabledReason"``: DisabledReason explains why the token was disabled, if applicable.

#### `type AccountAccessTokenCreate` (struct)

```go
type AccountAccessTokenCreate struct {
	// Name is the optional display name for the token.
	Name *string `json:"name,omitempty"`
	// ExpirationDate sets the optional expiration timestamp.
	ExpirationDate *string `json:"expirationDate,omitempty"`
	// Permissions restricts token permissions when provided.
	Permissions []AccountAccessTokenPermission `json:"permissions,omitempty"`
}
```

AccountAccessTokenCreate holds parameters for creating a subaccount API
access token (POST /v3/accounts/{id}/accessTokens).

**Campos:**

- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name is the optional display name for the token.
- `ExpirationDate` (`*string`) — tag ``json:"expirationDate,omitempty"``: ExpirationDate sets the optional expiration timestamp.
- `Permissions` (`[]AccountAccessTokenPermission`) — tag ``json:"permissions,omitempty"``: Permissions restricts token permissions when provided.

#### `type AccountAccessTokenList` (struct)

```go
type AccountAccessTokenList struct {
	// AccessTokens is the list of subaccount access tokens.
	AccessTokens []AccountAccessToken `json:"accessTokens"`
}
```

AccountAccessTokenList holds the list of access tokens returned by
GET /v3/accounts/{id}/accessTokens.

**Campos:**

- `AccessTokens` (`[]AccountAccessToken`) — tag ``json:"accessTokens"``: AccessTokens is the list of subaccount access tokens.

#### `type AccountAccessTokenPermission` (struct)

```go
type AccountAccessTokenPermission struct {
	// Name is the resource group permission name (required).
	Name string `json:"name"`
	// Scope is the access scope (required).
	Scope string `json:"scope"`
}
```

AccountAccessTokenPermission specifies a permission scope on a subaccount
API access token.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the resource group permission name (required).
- `Scope` (`string`) — tag ``json:"scope"``: Scope is the access scope (required).

#### `type AccountAccessTokenUpdate` (struct)

```go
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
```

AccountAccessTokenUpdate holds parameters for updating a subaccount API
access token (PUT /v3/accounts/{id}/accessTokens/{accessTokenId}).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the updated display name (required).
- `Enabled` (`bool`) — tag ``json:"enabled"``: Enabled activates or disables the token (required).
- `ExpirationDate` (`string`) — tag ``json:"expirationDate"``: ExpirationDate updates the expiration timestamp (required).
- `Permissions` (`[]AccountAccessTokenPermission`) — tag ``json:"permissions,omitempty"``: Permissions updates token permissions when provided.

#### `type AccountCity` (struct)

```go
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
```

AccountCity holds city metadata returned inside [CommercialInfo].

**Campos:**

- `Object` (`string`) — tag ``json:"object"``: Object is the Asaas resource type ("city").
- `ID` (`int`) — tag ``json:"id"``: ID is the Asaas numeric city identifier.
- `IBGECode` (`string`) — tag ``json:"ibgeCode"``: IBGECode is the IBGE municipality code.
- `Name` (`string`) — tag ``json:"name"``: Name is the city name.
- `DistrictCode` (`string`) — tag ``json:"districtCode"``: DistrictCode is the district code.
- `District` (`string`) — tag ``json:"district"``: District is the district name.
- `State` (`string`) — tag ``json:"state"``: State is the two-letter state abbreviation.

#### `type AccountCreate` (struct)

```go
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
```

AccountCreate holds parameters for creating an Asaas subaccount
(POST /v3/accounts).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the subaccount holder full or legal name (required).
- `Email` (`string`) — tag ``json:"email"``: Email is the subaccount primary email (required).
- `LoginEmail` (`*string`) — tag ``json:"loginEmail,omitempty"``: LoginEmail sets a separate login email.
- `CPFCNPJ` (`string`) — tag ``json:"cpfCnpj"``: CPFCNPJ is the holder CPF or CNPJ (required).
- `BirthDate` (`*Date`) — tag ``json:"birthDate,omitempty"``: BirthDate is the holder birth date (YYYY-MM-DD), required for individuals.
- `CompanyType` (`*string`) — tag ``json:"companyType,omitempty"``: CompanyType is the legal company type, required for legal entities.
- `Phone` (`*string`) — tag ``json:"phone,omitempty"``: Phone is the optional landline phone.
- `MobilePhone` (`string`) — tag ``json:"mobilePhone"``: MobilePhone is the mobile phone number (required).
- `Site` (`*string`) — tag ``json:"site,omitempty"``: Site is the optional business website URL.
- `IncomeValue` (`Money`) — tag ``json:"incomeValue"``: IncomeValue is the monthly revenue/income in BRL (required).
- `Address` (`string`) — tag ``json:"address"``: Address is the street address (required).
- `AddressNumber` (`string`) — tag ``json:"addressNumber"``: AddressNumber is the street number (required).
- `Complement` (`*string`) — tag ``json:"complement,omitempty"``: Complement is the optional address complement.
- `Province` (`string`) — tag ``json:"province"``: Province is the neighborhood (required).
- `PostalCode` (`string`) — tag ``json:"postalCode"``: PostalCode is the postal code (CEP) (required).
- `TaxRegime` (`*string`) — tag ``json:"taxRegime,omitempty"``: TaxRegime sets the tax regime.
- `AccessTokenConfig` (`*AccountAccessTokenCreate`) — tag ``json:"accessTokenConfig,omitempty"``: AccessTokenConfig configures the initial API access token.
- `Webhooks` (`[]WebhookConfigCreate`) — tag ``json:"webhooks,omitempty"``: Webhooks configures initial webhooks for the subaccount.

#### `type AccountDeleteResult` (struct)

```go
type AccountDeleteResult struct {
	// ID is the closed subaccount identifier.
	ID string `json:"id"`
	// Deleted reports whether the subaccount was closed.
	Deleted bool `json:"deleted"`
}
```

AccountDeleteResult holds confirmation returned by DELETE /v3/accounts/{id}.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the closed subaccount identifier.
- `Deleted` (`bool`) — tag ``json:"deleted"``: Deleted reports whether the subaccount was closed.

#### `type AccountDocumentDeleteResult` (struct)

```go
type AccountDocumentDeleteResult struct {
	// ID is the deleted document file identifier.
	ID string `json:"id"`
	// Deleted reports whether the document file was removed.
	Deleted bool `json:"deleted"`
}
```

AccountDocumentDeleteResult holds confirmation returned by
DELETE /v3/myAccount/documents/files/{id}.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the deleted document file identifier.
- `Deleted` (`bool`) — tag ``json:"deleted"``: Deleted reports whether the document file was removed.

#### `type AccountDocumentFile` (struct)

```go
type AccountDocumentFile struct {
	// ID is the unique document file identifier.
	ID string `json:"id"`
	// Status is the document review status.
	Status string `json:"status"`
}
```

AccountDocumentFile represents an uploaded White Label onboarding document.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the unique document file identifier.
- `Status` (`string`) — tag ``json:"status"``: Status is the document review status.

#### `type AccountDocumentGroup` (struct)

```go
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
```

AccountDocumentGroup represents a pending onboarding document requirement.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the document group identifier used to upload files.
- `Status` (`string`) — tag ``json:"status"``: Status is the group approval status.
- `Type` (`string`) — tag ``json:"type"``: Type is the document group category.
- `Title` (`string`) — tag ``json:"title"``: Title is the human-readable title.
- `Description` (`string`) — tag ``json:"description"``: Description explains what document is needed.
- `Responsible` (`*AccountDocumentResponsible`) — tag ``json:"responsible"``: Responsible identifies who must provide the document.
- `OnboardingURL` (`string`) — tag ``json:"onboardingUrl"``: OnboardingURL is the hosted onboarding link for self-upload.
- `OnboardingURLExpirationDate` (`string`) — tag ``json:"onboardingUrlExpirationDate"``: OnboardingURLExpirationDate is when OnboardingURL expires.
- `Documents` (`[]AccountDocumentFile`) — tag ``json:"documents"``: Documents lists files already submitted in this group.

#### `type AccountDocumentList` (struct)

```go
type AccountDocumentList struct {
	// RejectReasons summarizes any document rejection reasons.
	RejectReasons string `json:"rejectReasons"`
	// Data lists pending document groups.
	Data []AccountDocumentGroup `json:"data"`
}
```

AccountDocumentList holds pending onboarding documents returned by
GET /v3/myAccount/documents.

**Campos:**

- `RejectReasons` (`string`) — tag ``json:"rejectReasons"``: RejectReasons summarizes any document rejection reasons.
- `Data` (`[]AccountDocumentGroup`) — tag ``json:"data"``: Data lists pending document groups.

#### `type AccountDocumentResponsible` (struct)

```go
type AccountDocumentResponsible struct {
	// Name is the responsible person's name.
	Name string `json:"name"`
	// Type lists responsible role types. [AccountDocumentResponsible.UnmarshalJSON]
	// accepts either a single JSON string (as returned by the live API) or an
	// array of strings (as declared in the OpenAPI schema).
	Type []string `json:"type"`
}
```

AccountDocumentResponsible identifies the responsible person for a pending
onboarding document group.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the responsible person's name.
- `Type` (`[]string`) — tag ``json:"type"``: Type lists responsible role types. [AccountDocumentResponsible.UnmarshalJSON]

**Métodos:**

```go
func (r *AccountDocumentResponsible) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes [AccountDocumentResponsible], accepting type as either
a JSON string or an array of strings (the Asaas OpenAPI schema declares an
array while its example and the live API return a string).

#### `type AccountDocumentUpload` (struct)

```go
type AccountDocumentUpload struct {
	// Type is the document category (e.g. "IDENTIFICATION", "SOCIAL_CONTRACT").
	Type string
	// DocumentFile is the streaming file source to upload.
	DocumentFile UploadFile
}
```

AccountDocumentUpload holds multipart fields for
POST /v3/myAccount/documents/{id}.

**Campos:**

- `Type` (`string`): Type is the document category (e.g. "IDENTIFICATION", "SOCIAL_CONTRACT").
- `DocumentFile` (`UploadFile`): DocumentFile is the streaming file source to upload.

#### `type AccountEscrowConfig` (struct)

```go
type AccountEscrowConfig struct {
	// DaysToExpire is the number of days funds remain in escrow (required).
	DaysToExpire int `json:"daysToExpire"`
	// Enabled activates or disables escrow when non-nil.
	Enabled *bool `json:"enabled,omitempty"`
	// IsFeePayer controls whether the account pays the escrow fee when non-nil.
	IsFeePayer *bool `json:"isFeePayer,omitempty"`
}
```

AccountEscrowConfig holds escrow account configuration
(/v3/accounts/escrow and /v3/accounts/{id}/escrow).

**Campos:**

- `DaysToExpire` (`int`) — tag ``json:"daysToExpire"``: DaysToExpire is the number of days funds remain in escrow (required).
- `Enabled` (`*bool`) — tag ``json:"enabled,omitempty"``: Enabled activates or disables escrow when non-nil.
- `IsFeePayer` (`*bool`) — tag ``json:"isFeePayer,omitempty"``: IsFeePayer controls whether the account pays the escrow fee when non-nil.

#### `type AccountFees` (struct)

```go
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
```

AccountFees holds the account's full fee schedule (GET /v3/myAccount/fees/).

**Campos:**

- `Payment` (`*AccountFeesPayment`) — tag ``json:"payment,omitempty"``: Payment holds payment method fees (bankSlip, creditCard, debitCard, pix).
- `Transfer` (`*AccountFeesTransfer`) — tag ``json:"transfer,omitempty"``: Transfer holds transfer fees (monthlyTransfersWithoutFee, pix, ted).
- `Notification` (`*AccountFeesNotification`) — tag ``json:"notification,omitempty"``: Notification holds notification fees (phoneCall, whatsApp, messaging).
- `CreditBureauReport` (`*AccountFeesCreditBureauReport`) — tag ``json:"creditBureauReport,omitempty"``: CreditBureauReport holds Serasa lookup fees.
- `Invoice` (`*AccountFeesSingleValue`) — tag ``json:"invoice,omitempty"``: Invoice holds fiscal invoice issuance fee.
- `Anticipation` (`*AccountFeesAnticipation`) — tag ``json:"anticipation,omitempty"``: Anticipation holds anticipation fees (creditCard, bankSlip).
- `PaymentDunning` (`*AccountFeesSingleValue`) — tag ``json:"paymentDunning,omitempty"``: PaymentDunning holds dunning fees.

#### `type AccountFeesAnticipation` (struct)

```go
type AccountFeesAnticipation struct {
	// CreditCard holds credit card anticipation fees.
	CreditCard *AccountFeesAnticipationCreditCard `json:"creditCard,omitempty"`
	// BankSlip holds bank slip anticipation fees.
	BankSlip *AccountFeesAnticipationBankSlip `json:"bankSlip,omitempty"`
}
```

AccountFeesAnticipation groups receivable anticipation fees.

**Campos:**

- `CreditCard` (`*AccountFeesAnticipationCreditCard`) — tag ``json:"creditCard,omitempty"``: CreditCard holds credit card anticipation fees.
- `BankSlip` (`*AccountFeesAnticipationBankSlip`) — tag ``json:"bankSlip,omitempty"``: BankSlip holds bank slip anticipation fees.

#### `type AccountFeesAnticipationBankSlip` (struct)

```go
type AccountFeesAnticipationBankSlip struct {
	// MonthlyFeePercentage is the monthly anticipation fee percentage.
	MonthlyFeePercentage *Decimal `json:"monthlyFeePercentage,omitempty"`
}
```

AccountFeesAnticipationBankSlip holds bank slip anticipation fees.

**Campos:**

- `MonthlyFeePercentage` (`*Decimal`) — tag ``json:"monthlyFeePercentage,omitempty"``: MonthlyFeePercentage is the monthly anticipation fee percentage.

#### `type AccountFeesAnticipationCreditCard` (struct)

```go
type AccountFeesAnticipationCreditCard struct {
	// DetachedMonthlyFeeValue is the monthly anticipation fee for single charges.
	DetachedMonthlyFeeValue *Decimal `json:"detachedMonthlyFeeValue,omitempty"`
	// InstallmentMonthlyFeeValue is the monthly anticipation fee for installments.
	InstallmentMonthlyFeeValue *Decimal `json:"installmentMonthlyFeeValue,omitempty"`
}
```

AccountFeesAnticipationCreditCard holds credit card anticipation fees.

**Campos:**

- `DetachedMonthlyFeeValue` (`*Decimal`) — tag ``json:"detachedMonthlyFeeValue,omitempty"``: DetachedMonthlyFeeValue is the monthly anticipation fee for single charges.
- `InstallmentMonthlyFeeValue` (`*Decimal`) — tag ``json:"installmentMonthlyFeeValue,omitempty"``: InstallmentMonthlyFeeValue is the monthly anticipation fee for installments.

#### `type AccountFeesBankSlip` (struct)

```go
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
```

AccountFeesBankSlip holds bank slip fee details.

**Campos:**

- `DefaultValue` (`*Money`) — tag ``json:"defaultValue,omitempty"``: DefaultValue is the standard bank slip fee in BRL.
- `DiscountValue` (`*Money`) — tag ``json:"discountValue,omitempty"``: DiscountValue is the promotional bank slip fee in BRL, if active.
- `ExpirationDate` (`string`) — tag ``json:"expirationDate,omitempty"``: ExpirationDate is when the promotional discount expires.
- `DaysToReceive` (`int`) — tag ``json:"daysToReceive,omitempty"``: DaysToReceive is the settlement delay in business days.

#### `type AccountFeesCreditBureauReport` (struct)

```go
type AccountFeesCreditBureauReport struct {
	// NaturalPersonFeeValue is the individual (CPF) lookup fee in BRL.
	NaturalPersonFeeValue *Money `json:"naturalPersonFeeValue,omitempty"`
	// LegalPersonFeeValue is the company (CNPJ) lookup fee in BRL.
	LegalPersonFeeValue *Money `json:"legalPersonFeeValue,omitempty"`
}
```

AccountFeesCreditBureauReport holds Serasa lookup fees.

**Campos:**

- `NaturalPersonFeeValue` (`*Money`) — tag ``json:"naturalPersonFeeValue,omitempty"``: NaturalPersonFeeValue is the individual (CPF) lookup fee in BRL.
- `LegalPersonFeeValue` (`*Money`) — tag ``json:"legalPersonFeeValue,omitempty"``: LegalPersonFeeValue is the company (CNPJ) lookup fee in BRL.

#### `type AccountFeesCreditCard` (struct)

```go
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
```

AccountFeesCreditCard holds credit card fee details.

**Campos:**

- `OperationValue` (`*Money`) — tag ``json:"operationValue,omitempty"``: OperationValue is the fixed per-transaction fee in BRL.
- `OneInstallmentPercentage` (`*Decimal`) — tag ``json:"oneInstallmentPercentage,omitempty"``: OneInstallmentPercentage is the percentage fee for 1x payments.
- `UpToSixInstallmentsPercentage` (`*Decimal`) — tag ``json:"upToSixInstallmentsPercentage,omitempty"``: UpToSixInstallmentsPercentage is the percentage fee for 2x to 6x payments.
- `UpToTwelveInstallmentsPercentage` (`*Decimal`) — tag ``json:"upToTwelveInstallmentsPercentage,omitempty"``: UpToTwelveInstallmentsPercentage is the percentage fee for 7x to 12x payments.
- `UpToTwentyOneInstallmentsPercentage` (`*Decimal`) — tag ``json:"upToTwentyOneInstallmentsPercentage,omitempty"``: UpToTwentyOneInstallmentsPercentage is the percentage fee for 13x to 21x payments.
- `DiscountOneInstallmentPercentage` (`*Decimal`) — tag ``json:"discountOneInstallmentPercentage,omitempty"``: DiscountOneInstallmentPercentage is the promotional 1x percentage fee.
- `DiscountUpToSixInstallmentsPercentage` (`*Decimal`) — tag ``json:"discountUpToSixInstallmentsPercentage,omitempty"``: DiscountUpToSixInstallmentsPercentage is the promotional 2x-6x percentage fee.
- `DiscountUpToTwelveInstallmentsPercentage` (`*Decimal`) — tag ``json:"discountUpToTwelveInstallmentsPercentage,omitempty"``: DiscountUpToTwelveInstallmentsPercentage is the promotional 7x-12x percentage fee.
- `DiscountUpToTwentyOneInstallmentsPercentage` (`*Decimal`) — tag ``json:"discountUpToTwentyOneInstallmentsPercentage,omitempty"``: DiscountUpToTwentyOneInstallmentsPercentage is the promotional 13x-21x percentage fee.
- `DiscountExpiration` (`string`) — tag ``json:"discountExpiration,omitempty"``: DiscountExpiration is when the promotional discount expires.
- `DaysToReceive` (`int`) — tag ``json:"daysToReceive,omitempty"``: DaysToReceive is the settlement delay in days.

#### `type AccountFeesDebitCard` (struct)

```go
type AccountFeesDebitCard struct {
	// OperationValue is the fixed per-transaction fee in BRL.
	OperationValue *Money `json:"operationValue,omitempty"`
	// DefaultPercentage is the standard percentage fee.
	DefaultPercentage *Decimal `json:"defaultPercentage,omitempty"`
	// DaysToReceive is the settlement delay in days.
	DaysToReceive int `json:"daysToReceive,omitempty"`
}
```

AccountFeesDebitCard holds debit card fee details.

**Campos:**

- `OperationValue` (`*Money`) — tag ``json:"operationValue,omitempty"``: OperationValue is the fixed per-transaction fee in BRL.
- `DefaultPercentage` (`*Decimal`) — tag ``json:"defaultPercentage,omitempty"``: DefaultPercentage is the standard percentage fee.
- `DaysToReceive` (`int`) — tag ``json:"daysToReceive,omitempty"``: DaysToReceive is the settlement delay in days.

#### `type AccountFeesNotification` (struct)

```go
type AccountFeesNotification struct {
	// PhoneCallFeeValue is the voice call notification fee in BRL.
	PhoneCallFeeValue *Money `json:"phoneCallFeeValue,omitempty"`
	// WhatsAppFeeValue is the WhatsApp notification fee in BRL.
	WhatsAppFeeValue *Money `json:"whatsAppFeeValue,omitempty"`
	// MessagingFeeValue is the SMS/messaging notification fee in BRL.
	MessagingFeeValue *Money `json:"messagingFeeValue,omitempty"`
}
```

AccountFeesNotification holds customer notification fees.

**Campos:**

- `PhoneCallFeeValue` (`*Money`) — tag ``json:"phoneCallFeeValue,omitempty"``: PhoneCallFeeValue is the voice call notification fee in BRL.
- `WhatsAppFeeValue` (`*Money`) — tag ``json:"whatsAppFeeValue,omitempty"``: WhatsAppFeeValue is the WhatsApp notification fee in BRL.
- `MessagingFeeValue` (`*Money`) — tag ``json:"messagingFeeValue,omitempty"``: MessagingFeeValue is the SMS/messaging notification fee in BRL.

#### `type AccountFeesPayment` (struct)

```go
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
```

AccountFeesPayment groups payment method fees.

**Campos:**

- `BankSlip` (`*AccountFeesBankSlip`) — tag ``json:"bankSlip,omitempty"``: BankSlip holds bank slip fee details.
- `CreditCard` (`*AccountFeesCreditCard`) — tag ``json:"creditCard,omitempty"``: CreditCard holds credit card fee details.
- `DebitCard` (`*AccountFeesDebitCard`) — tag ``json:"debitCard,omitempty"``: DebitCard holds debit card fee details.
- `Pix` (`*AccountFeesPixPayment`) — tag ``json:"pix,omitempty"``: Pix holds Pix receiving fee details.

#### `type AccountFeesPixPayment` (struct)

```go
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
```

AccountFeesPixPayment holds Pix receiving fee details.

**Campos:**

- `FixedFeeValue` (`*Money`) — tag ``json:"fixedFeeValue,omitempty"``: FixedFeeValue is the fixed Pix fee in BRL.
- `FixedFeeValueWithDiscount` (`*Money`) — tag ``json:"fixedFeeValueWithDiscount,omitempty"``: FixedFeeValueWithDiscount is the promotional fixed Pix fee in BRL.
- `PercentageFee` (`*Decimal`) — tag ``json:"percentageFee,omitempty"``: PercentageFee is the percentage Pix fee.
- `MinimumFeeValue` (`*Money`) — tag ``json:"minimumFeeValue,omitempty"``: MinimumFeeValue is the minimum Pix fee in BRL.
- `MaximumFeeValue` (`*Money`) — tag ``json:"maximumFeeValue,omitempty"``: MaximumFeeValue is the maximum Pix fee in BRL.
- `DiscountExpiration` (`string`) — tag ``json:"discountExpiration,omitempty"``: DiscountExpiration is when the promotional discount expires.
- `MonthlyCreditsWithoutFee` (`int`) — tag ``json:"monthlyCreditsWithoutFee,omitempty"``: MonthlyCreditsWithoutFee is the number of free monthly Pix credits.
- `CreditsReceivedOfCurrentMonth` (`int`) — tag ``json:"creditsReceivedOfCurrentMonth,omitempty"``: CreditsReceivedOfCurrentMonth is the count of Pix credits received this month.

#### `type AccountFeesSingleValue` (struct)

```go
type AccountFeesSingleValue struct {
	// FeeValue is the per-operation fee in BRL.
	FeeValue *Money `json:"feeValue,omitempty"`
}
```

AccountFeesSingleValue holds a single fee value (used by Invoice and PaymentDunning).

**Campos:**

- `FeeValue` (`*Money`) — tag ``json:"feeValue,omitempty"``: FeeValue is the per-operation fee in BRL.

#### `type AccountFeesTransfer` (struct)

```go
type AccountFeesTransfer struct {
	// MonthlyTransfersWithoutFee is the number of free monthly transfers.
	MonthlyTransfersWithoutFee int `json:"monthlyTransfersWithoutFee,omitempty"`
	// Pix holds Pix transfer fee details.
	Pix *AccountFeesTransferPix `json:"pix,omitempty"`
	// Ted holds TED transfer fee details.
	Ted *AccountFeesTransferTed `json:"ted,omitempty"`
}
```

AccountFeesTransfer groups outbound transfer fees.

**Campos:**

- `MonthlyTransfersWithoutFee` (`int`) — tag ``json:"monthlyTransfersWithoutFee,omitempty"``: MonthlyTransfersWithoutFee is the number of free monthly transfers.
- `Pix` (`*AccountFeesTransferPix`) — tag ``json:"pix,omitempty"``: Pix holds Pix transfer fee details.
- `Ted` (`*AccountFeesTransferTed`) — tag ``json:"ted,omitempty"``: Ted holds TED transfer fee details.

#### `type AccountFeesTransferPix` (struct)

```go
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
```

AccountFeesTransferPix holds Pix transfer fee details.

**Campos:**

- `FeeValue` (`*Money`) — tag ``json:"feeValue,omitempty"``: FeeValue is the standard Pix transfer fee in BRL.
- `DiscountValue` (`*Money`) — tag ``json:"discountValue,omitempty"``: DiscountValue is the promotional Pix transfer fee in BRL.
- `ExpirationDate` (`string`) — tag ``json:"expirationDate,omitempty"``: ExpirationDate is when the promotional discount expires.
- `ConsideredInMonthlyTransfersWithoutFee` (`bool`) — tag ``json:"consideredInMonthlyTransfersWithoutFee,omitempty"``: ConsideredInMonthlyTransfersWithoutFee reports whether Pix counts toward free monthly transfers.

#### `type AccountFeesTransferTed` (struct)

```go
type AccountFeesTransferTed struct {
	// FeeValue is the standard TED transfer fee in BRL.
	FeeValue *Money `json:"feeValue,omitempty"`
	// ConsideredInMonthlyTransfersWithoutFee reports whether TED counts toward free monthly transfers.
	ConsideredInMonthlyTransfersWithoutFee bool `json:"consideredInMonthlyTransfersWithoutFee,omitempty"`
}
```

AccountFeesTransferTed holds TED transfer fee details.

**Campos:**

- `FeeValue` (`*Money`) — tag ``json:"feeValue,omitempty"``: FeeValue is the standard TED transfer fee in BRL.
- `ConsideredInMonthlyTransfersWithoutFee` (`bool`) — tag ``json:"consideredInMonthlyTransfersWithoutFee,omitempty"``: ConsideredInMonthlyTransfersWithoutFee reports whether TED counts toward free monthly transfers.

#### `type AccountListOptions` (struct)

```go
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
```

AccountListOptions configures pagination and filters for GET /v3/accounts.

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions holds pagination parameters.
- `CPFCNPJ` (`string`): CPFCNPJ filters by CPF or CNPJ.
- `Email` (`string`): Email filters by email.
- `Name` (`string`): Name filters by account name.
- `WalletID` (`string`): WalletID filters by wallet identifier.

#### `type AccountNumber` (struct)

```go
type AccountNumber struct {
	// Agency is the Asaas agency number.
	Agency string `json:"agency"`
	// Account is the Asaas account number.
	Account string `json:"account"`
	// AccountDigit is the check digit.
	AccountDigit string `json:"accountDigit"`
}
```

AccountNumber holds the Asaas agency and account numbers of an account.
Formatting and logging redact account digits.

**Campos:**

- `Agency` (`string`) — tag ``json:"agency"``: Agency is the Asaas agency number.
- `Account` (`string`) — tag ``json:"account"``: Account is the Asaas account number.
- `AccountDigit` (`string`) — tag ``json:"accountDigit"``: AccountDigit is the check digit.

**Métodos:**

```go
func (AccountNumber) Format(f fmt.State, _ rune)
```

- **Parâmetros:** `f fmt.State`, `_ rune`

Format redacts account numbers for all fmt verbs.

```go
func (AccountNumber) GoString() string
```

- **Retornos:** `string`

GoString redacts account numbers in %#v formatting.

```go
func (AccountNumber) LogValue() slog.Value
```

- **Retornos:** `slog.Value`

LogValue redacts account numbers in slog output.

```go
func (AccountNumber) String() string
```

- **Retornos:** `string`

String redacts account numbers.

#### `type AccountOpeningPermission` (struct)

```go
type AccountOpeningPermission struct {
	// Status is the BC Protege+ permission status.
	Status string `json:"status"`
	// BlockedPersons lists blocked individuals or companies, if any.
	BlockedPersons []AccountOpeningPermissionBlockedPerson `json:"blockedPersons"`
}
```

AccountOpeningPermission holds BC Protege+ status
(GET /v3/myAccount/accountOpeningPermission/).

**Campos:**

- `Status` (`string`) — tag ``json:"status"``: Status is the BC Protege+ permission status.
- `BlockedPersons` (`[]AccountOpeningPermissionBlockedPerson`) — tag ``json:"blockedPersons"``: BlockedPersons lists blocked individuals or companies, if any.

#### `type AccountOpeningPermissionBlockedPerson` (struct)

```go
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
```

AccountOpeningPermissionBlockedPerson describes a person blocked in BC
Protege+ checks.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the person name.
- `Document` (`string`) — tag ``json:"document"``: Document is the person CPF or CNPJ.
- `PersonType` (`PersonType`) — tag ``json:"personType"``: PersonType is FISICA or JURIDICA.
- `LastQueryDate` (`string`) — tag ``json:"lastQueryDate"``: LastQueryDate is the last BC Protege+ query timestamp.

#### `type AccountsService` (struct)

```go
type AccountsService struct {
	// client is the parent [Client] used to execute HTTP requests.
	client *Client
}
```

AccountsService provides operations on Asaas subaccounts, subaccount access
tokens, and escrow accounts (/v3/accounts and /v3/escrow). It is safe for
concurrent use.

**Métodos:**

```go
func (s *AccountsService) All(ctx context.Context, opts AccountListOptions) iter.Seq2[Account, error]
```

- **Parâmetros:** `ctx context.Context`, `opts AccountListOptions`
- **Retornos:** `iter.Seq2[Account, error]`

All returns a lazy [iter.Seq2] iterator over all subaccounts matching opts.

```go
func (s *AccountsService) Create(ctx context.Context, in AccountCreate) (Account, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in AccountCreate`
- **Retornos:** `Account`, `*Response`, `error`

Create creates a new Asaas subaccount (POST /v3/accounts). The one-time API
key is returned in `account.AccessToken.APIKey` ([Secret]); persist it with
`Reveal()` immediately. Create is never retried automatically on 5xx or
dropped connections.

```go
func (s *AccountsService) CreateAccessToken(ctx context.Context, id string, in AccountAccessTokenCreate) (AccountAccessToken, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `in AccountAccessTokenCreate`
- **Retornos:** `AccountAccessToken`, `*Response`, `error`

CreateAccessToken creates a new API access token for subaccount id
(POST /v3/accounts/{id}/accessTokens). The raw API key is returned once in
`token.APIKey` ([Secret]). It is never retried automatically.

```go
func (s *AccountsService) Delete(ctx context.Context, id string) (AccountDeleteResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `AccountDeleteResult`, `*Response`, `error`

Delete closes a non-BaaS subaccount (DELETE /v3/accounts/{id}). It is never
retried automatically.

```go
func (s *AccountsService) DeleteAccessToken(ctx context.Context, id, accessTokenID string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `accessTokenID string`
- **Retornos:** `*Response`, `error`

DeleteAccessToken revokes a subaccount API access token
(DELETE /v3/accounts/{id}/accessTokens/{accessTokenId}). It is never retried
automatically.

```go
func (s *AccountsService) FinishEscrow(ctx context.Context, escrowID string) (Payment, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `escrowID string`
- **Retornos:** `Payment`, `*Response`, `error`

FinishEscrow releases an active escrow hold early
(POST /v3/escrow/{id}/finish). It is never retried automatically.

```go
func (s *AccountsService) Get(ctx context.Context, id string) (Account, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `Account`, `*Response`, `error`

Get retrieves a single subaccount by id (GET /v3/accounts/{id}).

```go
func (s *AccountsService) GetDefaultEscrowConfig(ctx context.Context) (AccountEscrowConfig, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `AccountEscrowConfig`, `*Response`, `error`

GetDefaultEscrowConfig retrieves the default escrow config for all
subaccounts (GET /v3/accounts/escrow).

```go
func (s *AccountsService) GetEscrowConfig(ctx context.Context, id string) (AccountEscrowConfig, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `AccountEscrowConfig`, `*Response`, `error`

GetEscrowConfig retrieves the escrow config for subaccount id
(GET /v3/accounts/{id}/escrow).

```go
func (s *AccountsService) GetPaymentEscrow(ctx context.Context, paymentID string) (PaymentEscrow, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `paymentID string`
- **Retornos:** `PaymentEscrow`, `*Response`, `error`

GetPaymentEscrow retrieves the escrow guarantee details for payment id
(GET /v3/payments/{id}/escrow).

```go
func (s *AccountsService) List(ctx context.Context, opts AccountListOptions) (Page[Account], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts AccountListOptions`
- **Retornos:** `Page[Account]`, `*Response`, `error`

List retrieves a [Page] of subaccounts (GET /v3/accounts).

```go
func (s *AccountsService) ListAccessTokens(ctx context.Context, id string) (AccountAccessTokenList, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `AccountAccessTokenList`, `*Response`, `error`

ListAccessTokens lists API access tokens for subaccount id
(GET /v3/accounts/{id}/accessTokens).

```go
func (s *AccountsService) ResendActivationLink(ctx context.Context, id string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `*Response`, `error`

ResendActivationLink resends the activation link for a non-BaaS subaccount
(POST /v3/accounts/{id}/resendActivationLink). It is never retried
automatically.

```go
func (s *AccountsService) SaveDefaultEscrowConfig(ctx context.Context, in AccountEscrowConfig) (AccountEscrowConfig, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in AccountEscrowConfig`
- **Retornos:** `AccountEscrowConfig`, `*Response`, `error`

SaveDefaultEscrowConfig saves the default escrow config for all subaccounts
(POST /v3/accounts/escrow). It is never retried automatically.

```go
func (s *AccountsService) SaveEscrowConfig(ctx context.Context, id string, in AccountEscrowConfig) (AccountEscrowConfig, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `in AccountEscrowConfig`
- **Retornos:** `AccountEscrowConfig`, `*Response`, `error`

SaveEscrowConfig saves or updates the escrow config for subaccount id
(POST /v3/accounts/{id}/escrow). It is never retried automatically.

```go
func (s *AccountsService) UpdateAccessToken(ctx context.Context, id, accessTokenID string, in AccountAccessTokenUpdate) (AccountAccessToken, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `accessTokenID string`, `in AccountAccessTokenUpdate`
- **Retornos:** `AccountAccessToken`, `*Response`, `error`

UpdateAccessToken updates an existing subaccount API access token
(PUT /v3/accounts/{id}/accessTokens/{accessTokenId}). It is never retried
automatically.

#### `type Anticipation` (struct)

```go
type Anticipation struct {
	// Object is the Asaas resource type ("anticipation").
	Object string `json:"object"`
	// ID is the unique anticipation identifier.
	ID string `json:"id"`
	// Installment is the anticipated installment identifier, if any.
	Installment string `json:"installment"`
	// Payment is the anticipated payment identifier, if any.
	Payment string `json:"payment"`
	// Status is the current anticipation status.
	Status AnticipationStatus `json:"status"`
	// AnticipationDate is the credit date (YYYY-MM-DD).
	AnticipationDate Date `json:"anticipationDate"`
	// DueDate is the original due date (YYYY-MM-DD).
	DueDate Date `json:"dueDate"`
	// RequestDate is the date the anticipation was requested (YYYY-MM-DD).
	RequestDate Date `json:"requestDate"`
	// Fee is the anticipation fee in BRL.
	Fee *Money `json:"fee"`
	// AnticipationDays is the number of days anticipated.
	AnticipationDays int `json:"anticipationDays"`
	// NetValue is the net credited value in BRL.
	NetValue *Money `json:"netValue"`
	// TotalValue is the gross total value in BRL.
	TotalValue *Money `json:"totalValue"`
	// Value is the anticipated value in BRL.
	Value Money `json:"value"`
	// DenialObservation explains why the anticipation was denied, if any.
	DenialObservation string `json:"denialObservation"`
}
```

Anticipation represents an Asaas receivable anticipation (/v3/anticipations).

**Campos:**

- `Object` (`string`) — tag ``json:"object"``: Object is the Asaas resource type ("anticipation").
- `ID` (`string`) — tag ``json:"id"``: ID is the unique anticipation identifier.
- `Installment` (`string`) — tag ``json:"installment"``: Installment is the anticipated installment identifier, if any.
- `Payment` (`string`) — tag ``json:"payment"``: Payment is the anticipated payment identifier, if any.
- `Status` (`AnticipationStatus`) — tag ``json:"status"``: Status is the current anticipation status.
- `AnticipationDate` (`Date`) — tag ``json:"anticipationDate"``: AnticipationDate is the credit date (YYYY-MM-DD).
- `DueDate` (`Date`) — tag ``json:"dueDate"``: DueDate is the original due date (YYYY-MM-DD).
- `RequestDate` (`Date`) — tag ``json:"requestDate"``: RequestDate is the date the anticipation was requested (YYYY-MM-DD).
- `Fee` (`*Money`) — tag ``json:"fee"``: Fee is the anticipation fee in BRL.
- `AnticipationDays` (`int`) — tag ``json:"anticipationDays"``: AnticipationDays is the number of days anticipated.
- `NetValue` (`*Money`) — tag ``json:"netValue"``: NetValue is the net credited value in BRL.
- `TotalValue` (`*Money`) — tag ``json:"totalValue"``: TotalValue is the gross total value in BRL.
- `Value` (`Money`) — tag ``json:"value"``: Value is the anticipated value in BRL.
- `DenialObservation` (`string`) — tag ``json:"denialObservation"``: DenialObservation explains why the anticipation was denied, if any.

#### `type AnticipationConfiguration` (struct)

```go
type AnticipationConfiguration struct {
	// CreditCardAutomaticEnabled reports or sets automatic credit card anticipation.
	CreditCardAutomaticEnabled bool `json:"creditCardAutomaticEnabled"`
}
```

AnticipationConfiguration holds automatic anticipation settings
(GET/PUT /v3/anticipations/configurations).

**Campos:**

- `CreditCardAutomaticEnabled` (`bool`) — tag ``json:"creditCardAutomaticEnabled"``: CreditCardAutomaticEnabled reports or sets automatic credit card anticipation.

#### `type AnticipationCreate` (struct)

```go
type AnticipationCreate struct {
	// Installment is the installment ID to anticipate (mutually exclusive with Payment).
	Installment string
	// Payment is the payment ID to anticipate (mutually exclusive with Installment).
	Payment string
	// Documents holds optional supporting document files streamed as multipart.
	Documents []UploadFile
}
```

AnticipationCreate holds multipart parameters for requesting an anticipation
(POST /v3/anticipations). Provide either Payment or Installment.

**Campos:**

- `Installment` (`string`): Installment is the installment ID to anticipate (mutually exclusive with Payment).
- `Payment` (`string`): Payment is the payment ID to anticipate (mutually exclusive with Installment).
- `Documents` (`[]UploadFile`): Documents holds optional supporting document files streamed as multipart.

#### `type AnticipationLimitInfo` (struct)

```go
type AnticipationLimitInfo struct {
	// Total is the total limit in BRL.
	Total *Money `json:"total"`
	// Available is the currently available limit in BRL.
	Available *Money `json:"available"`
}
```

AnticipationLimitInfo holds total and available anticipation limits in BRL.

**Campos:**

- `Total` (`*Money`) — tag ``json:"total"``: Total is the total limit in BRL.
- `Available` (`*Money`) — tag ``json:"available"``: Available is the currently available limit in BRL.

#### `type AnticipationLimits` (struct)

```go
type AnticipationLimits struct {
	// CreditCard holds credit card anticipation limits.
	CreditCard *AnticipationLimitInfo `json:"creditCard"`
	// BankSlip holds bank slip anticipation limits.
	BankSlip *AnticipationLimitInfo `json:"bankSlip"`
}
```

AnticipationLimits holds credit card and bank slip anticipation limits
(GET /v3/anticipations/limits).

**Campos:**

- `CreditCard` (`*AnticipationLimitInfo`) — tag ``json:"creditCard"``: CreditCard holds credit card anticipation limits.
- `BankSlip` (`*AnticipationLimitInfo`) — tag ``json:"bankSlip"``: BankSlip holds bank slip anticipation limits.

#### `type AnticipationListOptions` (struct)

```go
type AnticipationListOptions struct {
	// ListOptions holds pagination parameters.
	ListOptions
	// Payment filters by payment identifier.
	Payment string
	// Installment filters by installment identifier.
	Installment string
	// Status filters by anticipation status.
	Status AnticipationStatus
}
```

AnticipationListOptions configures pagination and filters for listing
anticipations (GET /v3/anticipations).

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions holds pagination parameters.
- `Payment` (`string`): Payment filters by payment identifier.
- `Installment` (`string`): Installment filters by installment identifier.
- `Status` (`AnticipationStatus`): Status filters by anticipation status.

#### `type AnticipationSimulateRequest` (struct)

```go
type AnticipationSimulateRequest struct {
	// Installment is the installment ID to simulate.
	Installment *string `json:"installment,omitempty"`
	// Payment is the payment ID to simulate.
	Payment *string `json:"payment,omitempty"`
}
```

AnticipationSimulateRequest holds parameters for simulating an anticipation
(POST /v3/anticipations/simulate).

**Campos:**

- `Installment` (`*string`) — tag ``json:"installment,omitempty"``: Installment is the installment ID to simulate.
- `Payment` (`*string`) — tag ``json:"payment,omitempty"``: Payment is the payment ID to simulate.

#### `type AnticipationSimulateResponse` (struct)

```go
type AnticipationSimulateResponse struct {
	// Installment is the simulated installment ID, if any.
	Installment string `json:"installment"`
	// Payment is the simulated payment ID, if any.
	Payment string `json:"payment"`
	// AnticipationDate is the expected credit date (YYYY-MM-DD).
	AnticipationDate Date `json:"anticipationDate"`
	// DueDate is the original due date (YYYY-MM-DD).
	DueDate Date `json:"dueDate"`
	// Fee is the simulated fee in BRL.
	Fee *Money `json:"fee"`
	// AnticipationDays is the number of days anticipated.
	AnticipationDays int `json:"anticipationDays"`
	// NetValue is the net amount to receive in BRL.
	NetValue *Money `json:"netValue"`
	// TotalValue is the total gross amount in BRL.
	TotalValue *Money `json:"totalValue"`
	// Value is the anticipated base amount in BRL.
	Value Money `json:"value"`
	// IsDocumentationRequired reports whether supporting documents are needed.
	IsDocumentationRequired bool `json:"isDocumentationRequired"`
}
```

AnticipationSimulateResponse holds the simulation result returned by
POST /v3/anticipations/simulate.

**Campos:**

- `Installment` (`string`) — tag ``json:"installment"``: Installment is the simulated installment ID, if any.
- `Payment` (`string`) — tag ``json:"payment"``: Payment is the simulated payment ID, if any.
- `AnticipationDate` (`Date`) — tag ``json:"anticipationDate"``: AnticipationDate is the expected credit date (YYYY-MM-DD).
- `DueDate` (`Date`) — tag ``json:"dueDate"``: DueDate is the original due date (YYYY-MM-DD).
- `Fee` (`*Money`) — tag ``json:"fee"``: Fee is the simulated fee in BRL.
- `AnticipationDays` (`int`) — tag ``json:"anticipationDays"``: AnticipationDays is the number of days anticipated.
- `NetValue` (`*Money`) — tag ``json:"netValue"``: NetValue is the net amount to receive in BRL.
- `TotalValue` (`*Money`) — tag ``json:"totalValue"``: TotalValue is the total gross amount in BRL.
- `Value` (`Money`) — tag ``json:"value"``: Value is the anticipated base amount in BRL.
- `IsDocumentationRequired` (`bool`) — tag ``json:"isDocumentationRequired"``: IsDocumentationRequired reports whether supporting documents are needed.

#### `type AnticipationStatus` (named)

```go
type AnticipationStatus string
```

AnticipationStatus identifies the lifecycle state of a receivable
anticipation.

#### `type AnticipationsService` (struct)

```go
type AnticipationsService struct {
	// client is the parent [Client] used to execute HTTP requests.
	client *Client
}
```

AnticipationsService provides operations on Asaas receivable anticipations
(/v3/anticipations). It is safe for concurrent use.

**Métodos:**

```go
func (s *AnticipationsService) All(ctx context.Context, opts AnticipationListOptions) iter.Seq2[Anticipation, error]
```

- **Parâmetros:** `ctx context.Context`, `opts AnticipationListOptions`
- **Retornos:** `iter.Seq2[Anticipation, error]`

All returns a lazy [iter.Seq2] iterator over all [Anticipation] resources
matching opts.

```go
func (s *AnticipationsService) Cancel(ctx context.Context, id string) (Anticipation, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `Anticipation`, `*Response`, `error`

Cancel cancels a pending anticipation (POST /v3/anticipations/{id}/cancel).
It is never retried automatically.

```go
func (s *AnticipationsService) Create(ctx context.Context, in AnticipationCreate) (Anticipation, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in AnticipationCreate`
- **Retornos:** `Anticipation`, `*Response`, `error`

Create requests a receivable anticipation as multipart/form-data
(POST /v3/anticipations). Because this operation moves money, it is never
retried automatically on 5xx or dropped connections.

```go
func (s *AnticipationsService) Get(ctx context.Context, id string) (Anticipation, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `Anticipation`, `*Response`, `error`

Get retrieves a single [Anticipation] by id (GET /v3/anticipations/{id}).

```go
func (s *AnticipationsService) GetConfiguration(ctx context.Context) (AnticipationConfiguration, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `AnticipationConfiguration`, `*Response`, `error`

GetConfiguration retrieves automatic anticipation configuration
(GET /v3/anticipations/configurations).

```go
func (s *AnticipationsService) Limits(ctx context.Context) (AnticipationLimits, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `AnticipationLimits`, `*Response`, `error`

Limits retrieves account anticipation limits (GET /v3/anticipations/limits).

```go
func (s *AnticipationsService) List(ctx context.Context, opts AnticipationListOptions) (Page[Anticipation], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts AnticipationListOptions`
- **Retornos:** `Page[Anticipation]`, `*Response`, `error`

List retrieves a [Page] of [Anticipation] resources (GET /v3/anticipations).

```go
func (s *AnticipationsService) Simulate(ctx context.Context, in AnticipationSimulateRequest) (AnticipationSimulateResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in AnticipationSimulateRequest`
- **Retornos:** `AnticipationSimulateResponse`, `*Response`, `error`

Simulate calculates fees and net value for an anticipation
(POST /v3/anticipations/simulate). It is never retried automatically.

```go
func (s *AnticipationsService) UpdateConfiguration(ctx context.Context, in AnticipationConfiguration) (AnticipationConfiguration, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in AnticipationConfiguration`
- **Retornos:** `AnticipationConfiguration`, `*Response`, `error`

UpdateConfiguration updates automatic anticipation configuration
(PUT /v3/anticipations/configurations). It is never retried automatically.

#### `type Authenticator` (interface)

```go
type Authenticator interface {
	// Authenticate mutates req to attach authentication material.
	Authenticate(ctx context.Context, req *http.Request) error
}
```

Authenticator applies authentication credentials to an outgoing HTTP request.
Implementations must be safe for concurrent use if shared by a [Client].

**Métodos da interface:**

- `Authenticate` (`func(ctx context.Context, req *http.Request) error`): Authenticate mutates req to attach authentication material.

**Construtores:**

```go
func APIKeyAuth(key Secret) Authenticator
```

- **Parâmetros:** `key Secret`
- **Retornos:** `Authenticator`

APIKeyAuth returns an [Authenticator] that sends key in the Asaas
access_token request header.

#### `type AuthenticatorFunc` (named)

```go
type AuthenticatorFunc func(ctx context.Context, req *http.Request) error
```

AuthenticatorFunc adapts a plain function to the [Authenticator] interface.

**Métodos:**

```go
func (f AuthenticatorFunc) Authenticate(ctx context.Context, req *http.Request) error
```

- **Parâmetros:** `ctx context.Context`, `req *http.Request`
- **Retornos:** `error`

Authenticate calls f(ctx, req).

#### `type BankAccountType` (named)

```go
type BankAccountType string
```

BankAccountType identifies checking vs savings bank accounts.

#### `type BankSlipBillingInfo` (struct)

```go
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
```

BankSlipBillingInfo holds bank slip details inside [PaymentBillingInfo].

**Campos:**

- `IdentificationField` (`string`) — tag ``json:"identificationField"``: IdentificationField is the bank slip digitable line.
- `NossoNumero` (`string`) — tag ``json:"nossoNumero"``: NossoNumero is the unique bank slip number.
- `BarCode` (`string`) — tag ``json:"barCode"``: BarCode is the bank slip barcode.
- `BankSlipURL` (`string`) — tag ``json:"bankSlipUrl"``: BankSlipURL is the URL to download the bank slip PDF.
- `DaysAfterDueDateToRegistrationCancellation` (`*int`) — tag ``json:"daysAfterDueDateToRegistrationCancellation"``: DaysAfterDueDateToRegistrationCancellation is days after due date before cancellation.

#### `type Bill` (struct)

```go
type Bill struct {
	// Object is the Asaas resource type ("bill").
	Object string `json:"object"`
	// ID is the unique bill payment identifier.
	ID string `json:"id"`
	// Status is the current bill payment status.
	Status BillStatus `json:"status"`
	// Value is the paid amount in BRL.
	Value Money `json:"value"`
	// Discount is the discount amount in BRL.
	Discount *Money `json:"discount"`
	// Interest is the interest amount in BRL.
	Interest *Money `json:"interest"`
	// Fine is the fine amount in BRL.
	Fine *Money `json:"fine"`
	// IdentificationField is the boleto digitable line.
	IdentificationField string `json:"identificationField"`
	// DueDate is the bill due date (YYYY-MM-DD).
	DueDate Date `json:"dueDate"`
	// ScheduleDate is the scheduled payment date (YYYY-MM-DD).
	ScheduleDate Date `json:"scheduleDate"`
	// PaymentDate is the actual payment date (YYYY-MM-DD).
	PaymentDate Date `json:"paymentDate"`
	// Fee is the bill payment fee in BRL.
	Fee *Money `json:"fee"`
	// Description is the bill payment description.
	Description string `json:"description"`
	// CompanyName is the beneficiary company name.
	CompanyName string `json:"companyName"`
	// TransactionReceiptURL is the receipt URL.
	TransactionReceiptURL string `json:"transactionReceiptUrl"`
	// CanBeCancelled reports whether the bill payment can be canceled.
	CanBeCancelled bool `json:"canBeCancelled"`
	// ExternalReference is the caller's external identifier.
	ExternalReference string `json:"externalReference"`
	// FailReasons lists failure reasons, if any.
	FailReasons []string `json:"failReasons"`
}
```

Bill represents an Asaas bill payment (/v3/bill).

**Campos:**

- `Object` (`string`) — tag ``json:"object"``: Object is the Asaas resource type ("bill").
- `ID` (`string`) — tag ``json:"id"``: ID is the unique bill payment identifier.
- `Status` (`BillStatus`) — tag ``json:"status"``: Status is the current bill payment status.
- `Value` (`Money`) — tag ``json:"value"``: Value is the paid amount in BRL.
- `Discount` (`*Money`) — tag ``json:"discount"``: Discount is the discount amount in BRL.
- `Interest` (`*Money`) — tag ``json:"interest"``: Interest is the interest amount in BRL.
- `Fine` (`*Money`) — tag ``json:"fine"``: Fine is the fine amount in BRL.
- `IdentificationField` (`string`) — tag ``json:"identificationField"``: IdentificationField is the boleto digitable line.
- `DueDate` (`Date`) — tag ``json:"dueDate"``: DueDate is the bill due date (YYYY-MM-DD).
- `ScheduleDate` (`Date`) — tag ``json:"scheduleDate"``: ScheduleDate is the scheduled payment date (YYYY-MM-DD).
- `PaymentDate` (`Date`) — tag ``json:"paymentDate"``: PaymentDate is the actual payment date (YYYY-MM-DD).
- `Fee` (`*Money`) — tag ``json:"fee"``: Fee is the bill payment fee in BRL.
- `Description` (`string`) — tag ``json:"description"``: Description is the bill payment description.
- `CompanyName` (`string`) — tag ``json:"companyName"``: CompanyName is the beneficiary company name.
- `TransactionReceiptURL` (`string`) — tag ``json:"transactionReceiptUrl"``: TransactionReceiptURL is the receipt URL.
- `CanBeCancelled` (`bool`) — tag ``json:"canBeCancelled"``: CanBeCancelled reports whether the bill payment can be canceled.
- `ExternalReference` (`string`) — tag ``json:"externalReference"``: ExternalReference is the caller's external identifier.
- `FailReasons` (`[]string`) — tag ``json:"failReasons"``: FailReasons lists failure reasons, if any.

#### `type BillBankSlipInfo` (struct)

```go
type BillBankSlipInfo struct {
	// IdentificationField is the digitable line.
	IdentificationField string `json:"identificationField"`
	// Value is the payable amount in BRL.
	Value *Money `json:"value"`
	// DueDate is the due date (YYYY-MM-DD).
	DueDate Date `json:"dueDate"`
	// CompanyName is the company name.
	CompanyName string `json:"companyName"`
	// Bank is the issuing bank code.
	Bank string `json:"bank"`
	// BeneficiaryCPFCNPJ is the beneficiary CPF or CNPJ.
	BeneficiaryCPFCNPJ string `json:"beneficiaryCpfCnpj"`
	// BeneficiaryName is the beneficiary name.
	BeneficiaryName string `json:"beneficiaryName"`
	// AllowChangeValue reports whether the amount can be modified.
	AllowChangeValue bool `json:"allowChangeValue"`
	// MinValue is the minimum allowed amount in BRL.
	MinValue *Money `json:"minValue"`
	// MaxValue is the maximum allowed amount in BRL.
	MaxValue *Money `json:"maxValue"`
	// DiscountValue is the discount amount in BRL.
	DiscountValue *Money `json:"discountValue"`
	// InterestValue is the interest amount in BRL.
	InterestValue *Money `json:"interestValue"`
	// FineValue is the fine amount in BRL.
	FineValue *Money `json:"fineValue"`
	// OriginalValue is the original face value in BRL.
	OriginalValue *Money `json:"originalValue"`
	// TotalDiscountValue is the total discount in BRL.
	TotalDiscountValue *Money `json:"totalDiscountValue"`
	// TotalAdditionalValue is total interest + fine in BRL.
	TotalAdditionalValue *Money `json:"totalAdditionalValue"`
	// IsOverdue reports whether the bill is past due.
	IsOverdue bool `json:"isOverdue"`
	// TotalPaidValue is the total payable value in BRL.
	TotalPaidValue *Money `json:"totalPaidValue"`
}
```

BillBankSlipInfo holds beneficiary and value details returned by
POST /v3/bill/simulate. Formatting, logging, and public JSON marshaling
redact third-party beneficiary document and name.

**Campos:**

- `IdentificationField` (`string`) — tag ``json:"identificationField"``: IdentificationField is the digitable line.
- `Value` (`*Money`) — tag ``json:"value"``: Value is the payable amount in BRL.
- `DueDate` (`Date`) — tag ``json:"dueDate"``: DueDate is the due date (YYYY-MM-DD).
- `CompanyName` (`string`) — tag ``json:"companyName"``: CompanyName is the company name.
- `Bank` (`string`) — tag ``json:"bank"``: Bank is the issuing bank code.
- `BeneficiaryCPFCNPJ` (`string`) — tag ``json:"beneficiaryCpfCnpj"``: BeneficiaryCPFCNPJ is the beneficiary CPF or CNPJ.
- `BeneficiaryName` (`string`) — tag ``json:"beneficiaryName"``: BeneficiaryName is the beneficiary name.
- `AllowChangeValue` (`bool`) — tag ``json:"allowChangeValue"``: AllowChangeValue reports whether the amount can be modified.
- `MinValue` (`*Money`) — tag ``json:"minValue"``: MinValue is the minimum allowed amount in BRL.
- `MaxValue` (`*Money`) — tag ``json:"maxValue"``: MaxValue is the maximum allowed amount in BRL.
- `DiscountValue` (`*Money`) — tag ``json:"discountValue"``: DiscountValue is the discount amount in BRL.
- `InterestValue` (`*Money`) — tag ``json:"interestValue"``: InterestValue is the interest amount in BRL.
- `FineValue` (`*Money`) — tag ``json:"fineValue"``: FineValue is the fine amount in BRL.
- `OriginalValue` (`*Money`) — tag ``json:"originalValue"``: OriginalValue is the original face value in BRL.
- `TotalDiscountValue` (`*Money`) — tag ``json:"totalDiscountValue"``: TotalDiscountValue is the total discount in BRL.
- `TotalAdditionalValue` (`*Money`) — tag ``json:"totalAdditionalValue"``: TotalAdditionalValue is total interest + fine in BRL.
- `IsOverdue` (`bool`) — tag ``json:"isOverdue"``: IsOverdue reports whether the bill is past due.
- `TotalPaidValue` (`*Money`) — tag ``json:"totalPaidValue"``: TotalPaidValue is the total payable value in BRL.

**Métodos:**

```go
func (BillBankSlipInfo) Format(f fmt.State, _ rune)
```

- **Parâmetros:** `f fmt.State`, `_ rune`

Format redacts beneficiary identity for all fmt verbs.

```go
func (BillBankSlipInfo) GoString() string
```

- **Retornos:** `string`

GoString redacts beneficiary identity in %#v formatting.

```go
func (BillBankSlipInfo) LogValue() slog.Value
```

- **Retornos:** `slog.Value`

LogValue redacts beneficiary identity in slog output.

```go
func (BillBankSlipInfo) String() string
```

- **Retornos:** `string`

String redacts beneficiary identity.

#### `type BillCreate` (struct)

```go
type BillCreate struct {
	// IdentificationField is the boleto digitable line (required).
	IdentificationField string `json:"identificationField"`
	// ScheduleDate sets the scheduled payment date (YYYY-MM-DD).
	ScheduleDate *Date `json:"scheduleDate,omitempty"`
	// Description is an optional note.
	Description *string `json:"description,omitempty"`
	// Discount is the discount amount in BRL.
	Discount *Money `json:"discount,omitempty"`
	// Interest is the interest amount in BRL.
	Interest *Money `json:"interest,omitempty"`
	// Fine is the fine amount in BRL.
	Fine *Money `json:"fine,omitempty"`
	// DueDate overrides the due date (YYYY-MM-DD).
	DueDate *Date `json:"dueDate,omitempty"`
	// Value overrides the amount in BRL when allowed.
	Value *Money `json:"value,omitempty"`
	// ExternalReference is the caller's external identifier.
	ExternalReference *string `json:"externalReference,omitempty"`
}
```

BillCreate holds parameters for creating a bill payment (POST /v3/bill).

**Campos:**

- `IdentificationField` (`string`) — tag ``json:"identificationField"``: IdentificationField is the boleto digitable line (required).
- `ScheduleDate` (`*Date`) — tag ``json:"scheduleDate,omitempty"``: ScheduleDate sets the scheduled payment date (YYYY-MM-DD).
- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description is an optional note.
- `Discount` (`*Money`) — tag ``json:"discount,omitempty"``: Discount is the discount amount in BRL.
- `Interest` (`*Money`) — tag ``json:"interest,omitempty"``: Interest is the interest amount in BRL.
- `Fine` (`*Money`) — tag ``json:"fine,omitempty"``: Fine is the fine amount in BRL.
- `DueDate` (`*Date`) — tag ``json:"dueDate,omitempty"``: DueDate overrides the due date (YYYY-MM-DD).
- `Value` (`*Money`) — tag ``json:"value,omitempty"``: Value overrides the amount in BRL when allowed.
- `ExternalReference` (`*string`) — tag ``json:"externalReference,omitempty"``: ExternalReference is the caller's external identifier.

#### `type BillListOptions` (struct)

```go
type BillListOptions struct {
	// ListOptions holds pagination parameters.
	ListOptions
	// Status filters by bill payment status.
	Status BillStatus
}
```

BillListOptions configures pagination and status filtering for listing bill
payments (GET /v3/bill).

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions holds pagination parameters.
- `Status` (`BillStatus`): Status filters by bill payment status.

#### `type BillSimulateRequest` (struct)

```go
type BillSimulateRequest struct {
	// IdentificationField is the boleto digitable line.
	IdentificationField *string `json:"identificationField,omitempty"`
	// BarCode is the numeric barcode.
	BarCode *string `json:"barCode,omitempty"`
}
```

BillSimulateRequest holds parameters for simulating a bill payment
(POST /v3/bill/simulate).

**Campos:**

- `IdentificationField` (`*string`) — tag ``json:"identificationField,omitempty"``: IdentificationField is the boleto digitable line.
- `BarCode` (`*string`) — tag ``json:"barCode,omitempty"``: BarCode is the numeric barcode.

#### `type BillSimulateResponse` (struct)

```go
type BillSimulateResponse struct {
	// MinimumScheduleDate is the earliest date the bill can be scheduled (YYYY-MM-DD).
	MinimumScheduleDate Date `json:"minimumScheduleDate"`
	// Fee is the bill payment fee in BRL.
	Fee *Money `json:"fee"`
	// BankSlipInfo holds decoded boleto details.
	BankSlipInfo *BillBankSlipInfo `json:"bankSlipInfo"`
}
```

BillSimulateResponse holds the simulation result returned by
POST /v3/bill/simulate.

**Campos:**

- `MinimumScheduleDate` (`Date`) — tag ``json:"minimumScheduleDate"``: MinimumScheduleDate is the earliest date the bill can be scheduled (YYYY-MM-DD).
- `Fee` (`*Money`) — tag ``json:"fee"``: Fee is the bill payment fee in BRL.
- `BankSlipInfo` (`*BillBankSlipInfo`) — tag ``json:"bankSlipInfo"``: BankSlipInfo holds decoded boleto details.

#### `type BillStatus` (named)

```go
type BillStatus string
```

BillStatus identifies the lifecycle state of a bill payment.

#### `type BillingType` (named)

```go
type BillingType string
```

BillingType identifies the payment method of an Asaas charge or installment.
It is a typed string so new methods returned by the API decode without error.

#### `type BillsService` (struct)

```go
type BillsService struct {
	// client is the parent [Client] used to execute HTTP requests.
	client *Client
}
```

BillsService provides operations for paying and managing bills (/v3/bill).
It is safe for concurrent use.

**Métodos:**

```go
func (s *BillsService) All(ctx context.Context, opts BillListOptions) iter.Seq2[Bill, error]
```

- **Parâmetros:** `ctx context.Context`, `opts BillListOptions`
- **Retornos:** `iter.Seq2[Bill, error]`

All returns a lazy [iter.Seq2] iterator over all [Bill] resources matching
opts.

```go
func (s *BillsService) Cancel(ctx context.Context, id string) (Bill, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `Bill`, `*Response`, `error`

Cancel cancels a pending or scheduled bill payment
(POST /v3/bill/{id}/cancel). It is never retried automatically.

```go
func (s *BillsService) Create(ctx context.Context, in BillCreate) (Bill, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in BillCreate`
- **Retornos:** `Bill`, `*Response`, `error`

Create pays or schedules a bill (POST /v3/bill). Because this operation
moves money, it is never retried automatically on 5xx or dropped connections.

```go
func (s *BillsService) Get(ctx context.Context, id string) (Bill, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `Bill`, `*Response`, `error`

Get retrieves a single [Bill] by id (GET /v3/bill/{id}).

```go
func (s *BillsService) List(ctx context.Context, opts BillListOptions) (Page[Bill], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts BillListOptions`
- **Retornos:** `Page[Bill]`, `*Response`, `error`

List retrieves a [Page] of [Bill] resources (GET /v3/bill).

```go
func (s *BillsService) Simulate(ctx context.Context, in BillSimulateRequest) (BillSimulateResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in BillSimulateRequest`
- **Retornos:** `BillSimulateResponse`, `*Response`, `error`

Simulate simulates paying a bill by digitable line or barcode
(POST /v3/bill/simulate). It is never retried automatically.

#### `type CardTransactionType` (named)

```go
type CardTransactionType string
```

CardTransactionType identifies the transaction type when paying a charge via
POST /v3/payments/{id}/payWithCard.

#### `type ChargeType` (named)

```go
type ChargeType string
```

ChargeType identifies whether a payment link or checkout creates one-off,
installment, or recurring charges.

#### `type ChargebackCreditCard` (struct)

```go
type ChargebackCreditCard struct {
	// Number holds the last four digits of the card.
	Number string `json:"number"`
	// Brand is the card network brand.
	Brand CreditCardBrand `json:"brand"`
}
```

ChargebackCreditCard holds masked card information on a chargeback.

**Campos:**

- `Number` (`string`) — tag ``json:"number"``: Number holds the last four digits of the card.
- `Brand` (`CreditCardBrand`) — tag ``json:"brand"``: Brand is the card network brand.

#### `type ChargebackDisputeResult` (struct)

```go
type ChargebackDisputeResult struct {
	// ChargebackID is the disputed chargeback identifier.
	ChargebackID string `json:"chargebackId"`
	// Status is the dispute status.
	Status ChargebackDisputeStatus `json:"status"`
	// Files lists uploaded evidence filenames.
	Files []string `json:"files"`
}
```

ChargebackDisputeResult holds the response returned by
POST /v3/chargebacks/{id}/dispute.

**Campos:**

- `ChargebackID` (`string`) — tag ``json:"chargebackId"``: ChargebackID is the disputed chargeback identifier.
- `Status` (`ChargebackDisputeStatus`) — tag ``json:"status"``: Status is the dispute status.
- `Files` (`[]string`) — tag ``json:"files"``: Files lists uploaded evidence filenames.

#### `type ChargebackDisputeStatus` (named)

```go
type ChargebackDisputeStatus string
```

ChargebackDisputeStatus identifies the dispute decision status on a chargeback.

#### `type ChargebackListOptions` (struct)

```go
type ChargebackListOptions struct {
	// ListOptions holds pagination parameters.
	ListOptions
	// CreditCardBrand filters by card brand.
	CreditCardBrand CreditCardBrand
	// OriginDisputeDateFrom filters by originDisputeDate[ge].
	OriginDisputeDateFrom Date
	// OriginDisputeDateTo filters by originDisputeDate[le].
	OriginDisputeDateTo Date
	// OriginTransactionDateFrom filters by originTransactionDate[ge].
	OriginTransactionDateFrom Date
	// OriginTransactionDateTo filters by originTransactionDate[le].
	OriginTransactionDateTo Date
	// Status filters by chargeback status.
	Status ChargebackStatus
}
```

ChargebackListOptions configures pagination and filters for
GET /v3/chargebacks/.

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions holds pagination parameters.
- `CreditCardBrand` (`CreditCardBrand`): CreditCardBrand filters by card brand.
- `OriginDisputeDateFrom` (`Date`): OriginDisputeDateFrom filters by originDisputeDate[ge].
- `OriginDisputeDateTo` (`Date`): OriginDisputeDateTo filters by originDisputeDate[le].
- `OriginTransactionDateFrom` (`Date`): OriginTransactionDateFrom filters by originTransactionDate[ge].
- `OriginTransactionDateTo` (`Date`): OriginTransactionDateTo filters by originTransactionDate[le].
- `Status` (`ChargebackStatus`): Status filters by chargeback status.

#### `type ChargebackReason` (named)

```go
type ChargebackReason string
```

ChargebackReason identifies the reason code reported for a chargeback.
It is a typed string so new network reason codes decode without error.

#### `type ChargebackStatus` (named)

```go
type ChargebackStatus string
```

ChargebackStatus identifies the status of a payment chargeback.

#### `type ChargebacksService` (struct)

```go
type ChargebacksService struct {
	// client is the parent [Client] used to execute HTTP requests.
	client *Client
}
```

ChargebacksService provides chargeback listing, lookup, and dispute
submission operations (/v3/chargebacks and /v3/payments/{id}/chargeback). It
is safe for concurrent use.

**Métodos:**

```go
func (s *ChargebacksService) All(ctx context.Context, opts ChargebackListOptions) iter.Seq2[PaymentChargeback, error]
```

- **Parâmetros:** `ctx context.Context`, `opts ChargebackListOptions`
- **Retornos:** `iter.Seq2[PaymentChargeback, error]`

All returns a lazy [iter.Seq2] iterator over all [PaymentChargeback]
resources matching opts.

```go
func (s *ChargebacksService) CreateDispute(ctx context.Context, id string, files []UploadFile) (ChargebackDisputeResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `files []UploadFile`
- **Retornos:** `ChargebackDisputeResult`, `*Response`, `error`

CreateDispute submits dispute evidence files as multipart/form-data for
chargeback id (POST /v3/chargebacks/{id}/dispute). It is never retried
automatically.

```go
func (s *ChargebacksService) GetByPayment(ctx context.Context, paymentID string) (PaymentChargeback, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `paymentID string`
- **Retornos:** `PaymentChargeback`, `*Response`, `error`

GetByPayment retrieves the chargeback associated with payment id
(GET /v3/payments/{id}/chargeback).

```go
func (s *ChargebacksService) List(ctx context.Context, opts ChargebackListOptions) (Page[PaymentChargeback], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ChargebackListOptions`
- **Retornos:** `Page[PaymentChargeback]`, `*Response`, `error`

List retrieves a [Page] of [PaymentChargeback] resources
(GET /v3/chargebacks/).

#### `type CheckoutCallback` (struct)

```go
type CheckoutCallback struct {
	// SuccessURL is the redirect URL on payment success (required).
	SuccessURL string `json:"successUrl"`
	// CancelURL is the redirect URL when the buyer cancels (required).
	CancelURL string `json:"cancelUrl"`
	// ExpiredURL is the optional redirect URL when the session expires.
	ExpiredURL *string `json:"expiredUrl,omitempty"`
}
```

CheckoutCallback configures redirect URLs for a checkout session.

**Campos:**

- `SuccessURL` (`string`) — tag ``json:"successUrl"``: SuccessURL is the redirect URL on payment success (required).
- `CancelURL` (`string`) — tag ``json:"cancelUrl"``: CancelURL is the redirect URL when the buyer cancels (required).
- `ExpiredURL` (`*string`) — tag ``json:"expiredUrl,omitempty"``: ExpiredURL is the optional redirect URL when the session expires.

#### `type CheckoutCustomerData` (struct)

```go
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
```

CheckoutCustomerData pre-fills buyer information on a checkout session.
Formatting, logging, and public JSON marshaling redact personal documents.

**Campos:**

- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name is the buyer name.
- `CPFCNPJ` (`*string`) — tag ``json:"cpfCnpj,omitempty"``: CPFCNPJ is the buyer CPF or CNPJ.
- `Email` (`*string`) — tag ``json:"email,omitempty"``: Email is the buyer email address.
- `Phone` (`*string`) — tag ``json:"phone,omitempty"``: Phone is the buyer phone number.
- `Address` (`*string`) — tag ``json:"address,omitempty"``: Address is the street address.
- `AddressNumber` (`*int`) — tag ``json:"addressNumber,omitempty"``: AddressNumber is the street number.
- `Complement` (`*string`) — tag ``json:"complement,omitempty"``: Complement is the address complement.
- `Province` (`*string`) — tag ``json:"province,omitempty"``: Province is the neighborhood.
- `PostalCode` (`*string`) — tag ``json:"postalCode,omitempty"``: PostalCode is the postal code (CEP).
- `City` (`*int`) — tag ``json:"city,omitempty"``: City is the Asaas city identifier.

**Métodos:**

```go
func (CheckoutCustomerData) Format(f fmt.State, _ rune)
```

- **Parâmetros:** `f fmt.State`, `_ rune`

Format redacts buyer personal data for all fmt verbs.

```go
func (CheckoutCustomerData) GoString() string
```

- **Retornos:** `string`

GoString redacts buyer personal data in %#v formatting.

```go
func (CheckoutCustomerData) LogValue() slog.Value
```

- **Retornos:** `slog.Value`

LogValue redacts buyer personal data in slog output.

```go
func (CheckoutCustomerData) String() string
```

- **Retornos:** `string`

String redacts buyer personal data.

#### `type CheckoutInstallment` (struct)

```go
type CheckoutInstallment struct {
	// MaxInstallmentCount caps the number of installments offered.
	MaxInstallmentCount int `json:"maxInstallmentCount"`
}
```

CheckoutInstallment configures installment options for a checkout session.

**Campos:**

- `MaxInstallmentCount` (`int`) — tag ``json:"maxInstallmentCount"``: MaxInstallmentCount caps the number of installments offered.

#### `type CheckoutItem` (struct)

```go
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
```

CheckoutItem describes a line item in a checkout session.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the item name (required).
- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description is the optional item description.
- `ExternalReference` (`*string`) — tag ``json:"externalReference,omitempty"``: ExternalReference is the caller's external identifier for the item.
- `Quantity` (`int`) — tag ``json:"quantity"``: Quantity is the item quantity (required).
- `Value` (`Money`) — tag ``json:"value"``: Value is the unit price in BRL (required).
- `ImageBase64` (`string`) — tag ``json:"imageBase64"``: ImageBase64 is the base64-encoded product image (required by API).

#### `type CheckoutSession` (struct)

```go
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
```

CheckoutSession represents an Asaas checkout session returned by the API.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the unique checkout session identifier.
- `Link` (`string`) — tag ``json:"link"``: Link is the hosted checkout URL for the buyer.
- `Status` (`CheckoutStatus`) — tag ``json:"status"``: Status is the current session status.
- `MinutesToExpire` (`*int`) — tag ``json:"minutesToExpire"``: MinutesToExpire is the session TTL in minutes.
- `ExternalReference` (`string`) — tag ``json:"externalReference"``: ExternalReference is the caller's external identifier.
- `BillingTypes` (`[]BillingType`) — tag ``json:"billingTypes"``: BillingTypes lists allowed payment methods.
- `ChargeTypes` (`[]ChargeType`) — tag ``json:"chargeTypes"``: ChargeTypes lists allowed charge types.
- `Callback` (`*CheckoutCallback`) — tag ``json:"callback"``: Callback holds redirect URLs.
- `Items` (`[]CheckoutItem`) — tag ``json:"items"``: Items lists the checkout line items.
- `Subscription` (`*CheckoutSubscription`) — tag ``json:"subscription"``: Subscription holds subscription settings, if enabled.
- `Installment` (`*CheckoutInstallment`) — tag ``json:"installment"``: Installment holds installment settings, if enabled.
- `Split` (`[]CheckoutSplit`) — tag ``json:"split"``: Split holds split rules (note: Asaas returns "split" singular in responses).
- `CustomerData` (`*CheckoutCustomerData`) — tag ``json:"customerData"``: CustomerData holds pre-filled buyer information.

#### `type CheckoutSessionCreate` (struct)

```go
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
```

CheckoutSessionCreate holds parameters for creating a checkout session
(POST /v3/checkouts).

**Campos:**

- `BillingTypes` (`[]BillingType`) — tag ``json:"billingTypes"``: BillingTypes lists allowed payment methods (required).
- `ChargeTypes` (`[]ChargeType`) — tag ``json:"chargeTypes"``: ChargeTypes lists allowed charge types (required).
- `MinutesToExpire` (`*int`) — tag ``json:"minutesToExpire,omitempty"``: MinutesToExpire sets the session TTL in minutes.
- `ExternalReference` (`*string`) — tag ``json:"externalReference,omitempty"``: ExternalReference is the caller's external identifier.
- `Callback` (`CheckoutCallback`) — tag ``json:"callback"``: Callback configures redirect URLs (required).
- `Items` (`[]CheckoutItem`) — tag ``json:"items"``: Items lists line items (required).
- `CustomerData` (`*CheckoutCustomerData`) — tag ``json:"customerData,omitempty"``: CustomerData pre-fills buyer information.
- `Subscription` (`*CheckoutSubscription`) — tag ``json:"subscription,omitempty"``: Subscription configures subscription checkout.
- `Installment` (`*CheckoutInstallment`) — tag ``json:"installment,omitempty"``: Installment configures installment checkout.
- `Splits` (`[]CheckoutSplit`) — tag ``json:"splits,omitempty"``: Splits configures split rules (note: Asaas expects "splits" plural in requests).

#### `type CheckoutSplit` (struct)

```go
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
```

CheckoutSplit configures or reports a split rule on a checkout session.

**Campos:**

- `WalletID` (`string`) — tag ``json:"walletId"``: WalletID is the destination Asaas wallet identifier (required).
- `FixedValue` (`*Money`) — tag ``json:"fixedValue,omitempty"``: FixedValue is the fixed BRL amount.
- `PercentageValue` (`*Decimal`) — tag ``json:"percentageValue,omitempty"``: PercentageValue is the percentage rate.
- `TotalFixedValue` (`*Money`) — tag ``json:"totalFixedValue,omitempty"``: TotalFixedValue is the total fixed BRL amount across installments.

#### `type CheckoutStatus` (named)

```go
type CheckoutStatus string
```

CheckoutStatus identifies the lifecycle state of a checkout session.

#### `type CheckoutSubscription` (struct)

```go
type CheckoutSubscription struct {
	// Cycle is the recurrence billing cycle.
	Cycle SubscriptionCycle `json:"cycle"`
	// NextDueDate is the first due date (YYYY-MM-DD).
	NextDueDate *Date `json:"nextDueDate,omitempty"`
	// EndDate is the optional end date (YYYY-MM-DD).
	EndDate *Date `json:"endDate,omitempty"`
}
```

CheckoutSubscription configures subscription options for a checkout session.

**Campos:**

- `Cycle` (`SubscriptionCycle`) — tag ``json:"cycle"``: Cycle is the recurrence billing cycle.
- `NextDueDate` (`*Date`) — tag ``json:"nextDueDate,omitempty"``: NextDueDate is the first due date (YYYY-MM-DD).
- `EndDate` (`*Date`) — tag ``json:"endDate,omitempty"``: EndDate is the optional end date (YYYY-MM-DD).

#### `type CheckoutsService` (struct)

```go
type CheckoutsService struct {
	// client is the parent [Client] used to execute HTTP requests.
	client *Client
}
```

CheckoutsService provides operations on Asaas checkout sessions
(/v3/checkouts). It is safe for concurrent use.

**Métodos:**

```go
func (s *CheckoutsService) Cancel(ctx context.Context, id string) (CheckoutSession, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `CheckoutSession`, `*Response`, `error`

Cancel cancels an active checkout session (POST /v3/checkouts/{id}/cancel).
It is never retried automatically.

```go
func (s *CheckoutsService) Create(ctx context.Context, in CheckoutSessionCreate) (CheckoutSession, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CheckoutSessionCreate`
- **Retornos:** `CheckoutSession`, `*Response`, `error`

Create creates a new checkout session (POST /v3/checkouts). Create is never
retried automatically.

#### `type Client` (struct)

```go
type Client struct {
	// Customers provides operations on Asaas customer resources.
	Customers *CustomersService
	// Payments provides operations on Asaas payments, lean payments, documents,
	// refunds, and splits.
	Payments *PaymentsService
	// Installments provides operations on Asaas installment plans.
	Installments *InstallmentsService
	// CreditCards provides credit card tokenization and pre-authorization config
	// operations.
	CreditCards *CreditCardsService
	// Subscriptions provides operations on Asaas recurring subscriptions.
	Subscriptions *SubscriptionsService
	// PaymentLinks provides operations on Asaas hosted payment links and images.
	PaymentLinks *PaymentLinksService
	// Checkouts provides operations on Asaas checkout sessions.
	Checkouts *CheckoutsService
	// Pix provides operations for Pix keys, QR codes, transactions, Pix
	// Automático, and Pix Recorrente.
	Pix *PixService
	// Transfers provides bank, Pix, and internal Asaas transfer operations.
	Transfers *TransfersService
	// Bills provides bill payment operations.
	Bills *BillsService
	// Anticipations provides receivable anticipation operations.
	Anticipations *AnticipationsService
	// Finance provides account balance, statistics, and financial statement
	// operations.
	Finance *FinanceService
	// Invoices provides standalone fiscal invoice operations.
	Invoices *InvoicesService
	// FiscalInfo provides fiscal configuration and tax catalog operations.
	FiscalInfo *FiscalInfoService
	// Accounts provides subaccount, access token, and escrow operations.
	Accounts *AccountsService
	// MyAccount provides authenticated account profile, fees, branding,
	// wallets, BC Protege+, and onboarding document operations.
	MyAccount *MyAccountService
	// Webhooks provides webhook configuration management.
	Webhooks *WebhooksService
	// Notifications provides customer notification rule updates.
	Notifications *NotificationsService
	// Dunnings provides payment dunning (negativação) operations.
	Dunnings *DunningsService
	// CreditBureau provides Serasa credit bureau report operations.
	CreditBureau *CreditBureauService
	// Chargebacks provides chargeback listing and dispute submission.
	Chargebacks *ChargebacksService
	// MobileRecharges provides mobile phone recharge operations.
	MobileRecharges *MobileRechargesService
	// Sandbox provides sandbox-only simulation actions.
	Sandbox *SandboxService

	// env is the selected Asaas environment (Production or Sandbox).
	env Environment
	// baseURL is the validated base URL including any path prefix.
	baseURL *url.URL
	// httpClient is a private copy of the HTTP client with safe redirect rules.
	httpClient *http.Client
	// auth applies authentication to each outgoing request attempt.
	auth Authenticator
	// timeout is the per-attempt timeout enforced via request context.
	timeout time.Duration
	// userAgent is sent in the User-Agent header on every request.
	userAgent string
	// headers holds extra static headers sent on every request.
	headers http.Header
	// retry controls automatic retries for transient failures.
	retry RetryPolicy
	// logger receives Debug-level request logs when non-nil.
	logger *slog.Logger
	// maxResponseBytes limits the bytes read from any response body.
	maxResponseBytes int64
	// now supplies the current time for logging and Retry-After calculations.
	now func() time.Time
}
```

Client is a safe-for-concurrent-use HTTP client for the Asaas API.

**Campos:**

- `Customers` (`*CustomersService`): Customers provides operations on Asaas customer resources.
- `Payments` (`*PaymentsService`): Payments provides operations on Asaas payments, lean payments, documents,
- `Installments` (`*InstallmentsService`): Installments provides operations on Asaas installment plans.
- `CreditCards` (`*CreditCardsService`): CreditCards provides credit card tokenization and pre-authorization config
- `Subscriptions` (`*SubscriptionsService`): Subscriptions provides operations on Asaas recurring subscriptions.
- `PaymentLinks` (`*PaymentLinksService`): PaymentLinks provides operations on Asaas hosted payment links and images.
- `Checkouts` (`*CheckoutsService`): Checkouts provides operations on Asaas checkout sessions.
- `Pix` (`*PixService`): Pix provides operations for Pix keys, QR codes, transactions, Pix
- `Transfers` (`*TransfersService`): Transfers provides bank, Pix, and internal Asaas transfer operations.
- `Bills` (`*BillsService`): Bills provides bill payment operations.
- `Anticipations` (`*AnticipationsService`): Anticipations provides receivable anticipation operations.
- `Finance` (`*FinanceService`): Finance provides account balance, statistics, and financial statement
- `Invoices` (`*InvoicesService`): Invoices provides standalone fiscal invoice operations.
- `FiscalInfo` (`*FiscalInfoService`): FiscalInfo provides fiscal configuration and tax catalog operations.
- `Accounts` (`*AccountsService`): Accounts provides subaccount, access token, and escrow operations.
- `MyAccount` (`*MyAccountService`): MyAccount provides authenticated account profile, fees, branding,
- `Webhooks` (`*WebhooksService`): Webhooks provides webhook configuration management.
- `Notifications` (`*NotificationsService`): Notifications provides customer notification rule updates.
- `Dunnings` (`*DunningsService`): Dunnings provides payment dunning (negativação) operations.
- `CreditBureau` (`*CreditBureauService`): CreditBureau provides Serasa credit bureau report operations.
- `Chargebacks` (`*ChargebacksService`): Chargebacks provides chargeback listing and dispute submission.
- `MobileRecharges` (`*MobileRechargesService`): MobileRecharges provides mobile phone recharge operations.
- `Sandbox` (`*SandboxService`): Sandbox provides sandbox-only simulation actions.

**Construtores:**

```go
func NewClient(opts ...Option) (*Client, error)
```

- **Parâmetros:** `opts ...Option`
- **Retornos:** `*Client`, `error`

NewClient constructs a new [Client] configured with opts. It never mutates
any [*http.Client] supplied via [WithHTTPClient] and never uses
[http.DefaultClient].

```go
func NewClientFromEnv(opts ...Option) (*Client, error)
```

- **Parâmetros:** `opts ...Option`
- **Retornos:** `*Client`, `error`

NewClientFromEnv constructs a [Client] configured from ASAAS_API_KEY,
ASAAS_ENVIRONMENT, ASAAS_BASE_URL, ASAAS_TIMEOUT, and ASAAS_USER_AGENT.
Explicit [Option] values passed in opts take precedence over environment
variables, and [WithBaseURL] (or ASAAS_BASE_URL) always takes precedence over
[WithEnvironment] (or ASAAS_ENVIRONMENT). It returns [ErrMissingCredentials]
if no authentication is configured by either the environment or opts.

#### `type CommercialInfo` (struct)

```go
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
```

CommercialInfo holds commercial profile information for the authenticated
account (GET/POST /v3/myAccount/commercialInfo/).

**Campos:**

- `Status` (`string`) — tag ``json:"status"``: Status is the commercial info approval status.
- `PersonType` (`PersonType`) — tag ``json:"personType"``: PersonType is FISICA or JURIDICA.
- `CPFCNPJ` (`string`) — tag ``json:"cpfCnpj"``: CPFCNPJ is the account CPF or CNPJ.
- `Name` (`string`) — tag ``json:"name"``: Name is the account holder name.
- `BirthDate` (`Date`) — tag ``json:"birthDate"``: BirthDate is the holder birth date (YYYY-MM-DD).
- `CompanyName` (`string`) — tag ``json:"companyName"``: CompanyName is the legal company name.
- `TradingName` (`string`) — tag ``json:"tradingName"``: TradingName is the business trading name.
- `CompanyType` (`string`) — tag ``json:"companyType"``: CompanyType is the legal company type.
- `IncomeValue` (`*Money`) — tag ``json:"incomeValue"``: IncomeValue is the declared monthly income/revenue in BRL.
- `Email` (`string`) — tag ``json:"email"``: Email is the commercial contact email.
- `Phone` (`string`) — tag ``json:"phone"``: Phone is the landline phone.
- `MobilePhone` (`string`) — tag ``json:"mobilePhone"``: MobilePhone is the mobile phone.
- `PostalCode` (`string`) — tag ``json:"postalCode"``: PostalCode is the postal code (CEP).
- `Address` (`string`) — tag ``json:"address"``: Address is the street address.
- `AddressNumber` (`string`) — tag ``json:"addressNumber"``: AddressNumber is the street number.
- `Complement` (`string`) — tag ``json:"complement"``: Complement is the address complement.
- `Province` (`string`) — tag ``json:"province"``: Province is the neighborhood.
- `City` (`*AccountCity`) — tag ``json:"city"``: City holds structured city metadata.
- `Site` (`string`) — tag ``json:"site"``: Site is the business website URL.
- `TaxRegime` (`string`) — tag ``json:"taxRegime"``: TaxRegime is the tax regime code.
- `DenialReason` (`string`) — tag ``json:"denialReason"``: DenialReason explains why commercial info was denied, if any.
- `AvailableCompanyNames` (`[]string`) — tag ``json:"availableCompanyNames"``: AvailableCompanyNames lists allowed company names for selection.
- `CommercialInfoExpiration` (`*CommercialInfoExpiration`) — tag ``json:"commercialInfoExpiration"``: CommercialInfoExpiration holds commercial info renewal dates.

#### `type CommercialInfoExpiration` (struct)

```go
type CommercialInfoExpiration struct {
	// IsExpired reports whether commercial info needs confirmation.
	IsExpired bool `json:"isExpired"`
	// ScheduledDate is the scheduled expiration timestamp.
	ScheduledDate string `json:"scheduledDate"`
}
```

CommercialInfoExpiration holds commercial data renewal dates on an account.

**Campos:**

- `IsExpired` (`bool`) — tag ``json:"isExpired"``: IsExpired reports whether commercial info needs confirmation.
- `ScheduledDate` (`string`) — tag ``json:"scheduledDate"``: ScheduledDate is the scheduled expiration timestamp.

#### `type CommercialInfoUpdate` (struct)

```go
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
```

CommercialInfoUpdate holds fields to update commercial info
(POST /v3/myAccount/commercialInfo/).

**Campos:**

- `PersonType` (`*PersonType`) — tag ``json:"personType,omitempty"``: PersonType updates FISICA or JURIDICA.
- `CPFCNPJ` (`*string`) — tag ``json:"cpfCnpj,omitempty"``: CPFCNPJ updates CPF or CNPJ.
- `BirthDate` (`*Date`) — tag ``json:"birthDate,omitempty"``: BirthDate updates birth date.
- `CompanyType` (`*string`) — tag ``json:"companyType,omitempty"``: CompanyType updates legal company type.
- `CompanyName` (`*string`) — tag ``json:"companyName,omitempty"``: CompanyName updates legal company name.
- `IncomeValue` (`*Money`) — tag ``json:"incomeValue,omitempty"``: IncomeValue updates monthly revenue in BRL.
- `Email` (`*string`) — tag ``json:"email,omitempty"``: Email updates contact email.
- `Phone` (`*string`) — tag ``json:"phone,omitempty"``: Phone updates landline phone.
- `MobilePhone` (`*string`) — tag ``json:"mobilePhone,omitempty"``: MobilePhone updates mobile phone.
- `Site` (`*string`) — tag ``json:"site,omitempty"``: Site updates website URL.
- `PostalCode` (`*string`) — tag ``json:"postalCode,omitempty"``: PostalCode updates CEP.
- `Address` (`*string`) — tag ``json:"address,omitempty"``: Address updates street address.
- `AddressNumber` (`*string`) — tag ``json:"addressNumber,omitempty"``: AddressNumber updates street number.
- `Complement` (`*string`) — tag ``json:"complement,omitempty"``: Complement updates address complement.
- `Province` (`*string`) — tag ``json:"province,omitempty"``: Province updates neighborhood.
- `TaxRegime` (`*string`) — tag ``json:"taxRegime,omitempty"``: TaxRegime updates tax regime.

#### `type ContractualEffectRestriction` (struct)

```go
type ContractualEffectRestriction struct {
	// ExternalIdentifier is the registry external identifier.
	ExternalIdentifier string `json:"externalIdentifier"`
	// BeneficiaryCPFCNPJ is the beneficiary CPF or CNPJ holding the lien.
	BeneficiaryCPFCNPJ string `json:"beneficiaryCpfCnpj"`
}
```

ContractualEffectRestriction represents a receivable registration lock
blocking payment anticipation
(GET /v3/payments/{id}/contractualEffectRestrictions).

**Campos:**

- `ExternalIdentifier` (`string`) — tag ``json:"externalIdentifier"``: ExternalIdentifier is the registry external identifier.
- `BeneficiaryCPFCNPJ` (`string`) — tag ``json:"beneficiaryCpfCnpj"``: BeneficiaryCPFCNPJ is the beneficiary CPF or CNPJ holding the lien.

#### `type CreditBureauListOptions` (struct)

```go
type CreditBureauListOptions struct {
	// ListOptions holds pagination parameters.
	ListOptions
	// StartDate filters reports created on or after this date (YYYY-MM-DD).
	StartDate Date
	// EndDate filters reports created on or before this date (YYYY-MM-DD).
	EndDate Date
}
```

CreditBureauListOptions configures pagination and date filters for
GET /v3/creditBureauReport.

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions holds pagination parameters.
- `StartDate` (`Date`): StartDate filters reports created on or after this date (YYYY-MM-DD).
- `EndDate` (`Date`): EndDate filters reports created on or before this date (YYYY-MM-DD).

#### `type CreditBureauReport` (struct)

```go
type CreditBureauReport struct {
	// ID is the unique report identifier.
	ID string `json:"id"`
	// DateCreated is the consultation date (YYYY-MM-DD).
	DateCreated Date `json:"dateCreated"`
	// CPFCNPJ is the consulted CPF or CNPJ.
	CPFCNPJ string `json:"cpfCnpj"`
	// Customer is the associated customer identifier, if any.
	Customer string `json:"customer"`
	// DownloadReport is the URL to download the PDF report.
	DownloadReport string `json:"downloadReport"`
	// ReportFile is the stored report filename.
	ReportFile string `json:"reportFile"`
}
```

CreditBureauReport represents a Serasa credit bureau consultation
(/v3/creditBureauReport).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the unique report identifier.
- `DateCreated` (`Date`) — tag ``json:"dateCreated"``: DateCreated is the consultation date (YYYY-MM-DD).
- `CPFCNPJ` (`string`) — tag ``json:"cpfCnpj"``: CPFCNPJ is the consulted CPF or CNPJ.
- `Customer` (`string`) — tag ``json:"customer"``: Customer is the associated customer identifier, if any.
- `DownloadReport` (`string`) — tag ``json:"downloadReport"``: DownloadReport is the URL to download the PDF report.
- `ReportFile` (`string`) — tag ``json:"reportFile"``: ReportFile is the stored report filename.

#### `type CreditBureauReportCreate` (struct)

```go
type CreditBureauReportCreate struct {
	// Customer is an existing customer ID to consult.
	Customer *string `json:"customer,omitempty"`
	// CPFCNPJ is a CPF or CNPJ to consult directly.
	CPFCNPJ *string `json:"cpfCnpj,omitempty"`
}
```

CreditBureauReportCreate holds parameters for requesting a Serasa credit
bureau report (POST /v3/creditBureauReport).

**Campos:**

- `Customer` (`*string`) — tag ``json:"customer,omitempty"``: Customer is an existing customer ID to consult.
- `CPFCNPJ` (`*string`) — tag ``json:"cpfCnpj,omitempty"``: CPFCNPJ is a CPF or CNPJ to consult directly.

#### `type CreditBureauService` (struct)

```go
type CreditBureauService struct {
	// client is the parent [Client] used to execute HTTP requests.
	client *Client
}
```

CreditBureauService provides Serasa credit bureau report operations
(/v3/creditBureauReport). It is safe for concurrent use.

**Métodos:**

```go
func (s *CreditBureauService) All(ctx context.Context, opts CreditBureauListOptions) iter.Seq2[CreditBureauReport, error]
```

- **Parâmetros:** `ctx context.Context`, `opts CreditBureauListOptions`
- **Retornos:** `iter.Seq2[CreditBureauReport, error]`

All returns a lazy [iter.Seq2] iterator over all [CreditBureauReport]
resources matching opts.

```go
func (s *CreditBureauService) Create(ctx context.Context, in CreditBureauReportCreate) (CreditBureauReport, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreditBureauReportCreate`
- **Retornos:** `CreditBureauReport`, `*Response`, `error`

Create requests a Serasa credit bureau consultation
(POST /v3/creditBureauReport). Because this operation incurs a consultation
fee, it is never retried automatically on 5xx or dropped connections.

```go
func (s *CreditBureauService) Get(ctx context.Context, id string) (CreditBureauReport, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `CreditBureauReport`, `*Response`, `error`

Get retrieves a single [CreditBureauReport] by id
(GET /v3/creditBureauReport/{id}).

```go
func (s *CreditBureauService) List(ctx context.Context, opts CreditBureauListOptions) (Page[CreditBureauReport], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts CreditBureauListOptions`
- **Retornos:** `Page[CreditBureauReport]`, `*Response`, `error`

List retrieves a [Page] of [CreditBureauReport] resources
(GET /v3/creditBureauReport).

#### `type CreditCard` (struct)

```go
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
```

CreditCard holds raw credit card data sent to tokenize or charge a card.
Its [CreditCard.String], [CreditCard.GoString], and [CreditCard.LogValue]
methods always redact all fields so card numbers and CVVs never leak into
logs or formatted output.

**Campos:**

- `HolderName` (`string`) — tag ``json:"holderName"``: HolderName is the cardholder name printed on the card.
- `Number` (`string`) — tag ``json:"number"``: Number is the full primary account number (PAN).
- `ExpiryMonth` (`string`) — tag ``json:"expiryMonth"``: ExpiryMonth is the two-digit expiration month ("01" to "12").
- `ExpiryYear` (`string`) — tag ``json:"expiryYear"``: ExpiryYear is the four-digit expiration year (e.g. "2028").
- `CCV` (`string`) — tag ``json:"ccv"``: CCV is the card security code (3 or 4 digits).

**Métodos:**

```go
func (CreditCard) Format(f fmt.State, _ rune)
```

- **Parâmetros:** `f fmt.State`, `_ rune`

Format redacts the credit card fields for all fmt verbs (%d, %x, %s, %v, etc.).

```go
func (CreditCard) GoString() string
```

- **Retornos:** `string`

GoString redacts the credit card fields in %#v formatting.

```go
func (CreditCard) LogValue() slog.Value
```

- **Retornos:** `slog.Value`

LogValue redacts the credit card fields in structured slog output.

```go
func (CreditCard) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON redacts the credit card fields when serialized outside the SDK.

```go
func (CreditCard) String() string
```

- **Retornos:** `string`

String redacts the credit card fields.

#### `type CreditCardBrand` (named)

```go
type CreditCardBrand string
```

CreditCardBrand identifies a credit card network returned by the Asaas API.
It is a typed string so new brands decode without error.

#### `type CreditCardDeviceInfo` (struct)

```go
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
```

CreditCardDeviceInfo holds browser and device telemetry for 3DS2 card
authentication.

**Campos:**

- `ColorDepth` (`int`) — tag ``json:"colorDepth"``: ColorDepth is the browser screen color depth in bits (e.g. 24).
- `ScreenHeight` (`int`) — tag ``json:"screenHeight"``: ScreenHeight is the browser screen height in pixels.
- `ScreenWidth` (`int`) — tag ``json:"screenWidth"``: ScreenWidth is the browser screen width in pixels.
- `TimeZoneOffset` (`int`) — tag ``json:"timeZoneOffset"``: TimeZoneOffset is the client time zone offset in hours.
- `Language` (`string`) — tag ``json:"language"``: Language is the client browser language tag (e.g. "pt-BR").
- `UserAgent` (`string`) — tag ``json:"userAgent"``: UserAgent is the client browser User-Agent string.
- `RemoteIP` (`string`) — tag ``json:"remoteIp"``: RemoteIP is the client IP address.

#### `type CreditCardHolderInfo` (struct)

```go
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
```

CreditCardHolderInfo holds the cardholder billing details required when
charging or tokenizing a credit card. Its formatting and logging methods
always redact all fields.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the cardholder full name.
- `Email` (`string`) — tag ``json:"email"``: Email is the cardholder email address.
- `CPFCNPJ` (`string`) — tag ``json:"cpfCnpj"``: CPFCNPJ is the cardholder CPF or CNPJ document number.
- `PostalCode` (`string`) — tag ``json:"postalCode"``: PostalCode is the cardholder postal code (CEP).
- `AddressNumber` (`string`) — tag ``json:"addressNumber"``: AddressNumber is the street number of the cardholder address.
- `AddressComplement` (`*string`) — tag ``json:"addressComplement,omitempty"``: AddressComplement is the optional address complement.
- `Phone` (`string`) — tag ``json:"phone"``: Phone is the cardholder landline phone number.
- `MobilePhone` (`*string`) — tag ``json:"mobilePhone,omitempty"``: MobilePhone is the optional cardholder mobile phone number.

**Métodos:**

```go
func (CreditCardHolderInfo) Format(f fmt.State, _ rune)
```

- **Parâmetros:** `f fmt.State`, `_ rune`

Format redacts the cardholder details for all fmt verbs.

```go
func (CreditCardHolderInfo) GoString() string
```

- **Retornos:** `string`

GoString redacts the cardholder details in %#v formatting.

```go
func (CreditCardHolderInfo) LogValue() slog.Value
```

- **Retornos:** `slog.Value`

LogValue redacts the cardholder details in structured slog output.

```go
func (CreditCardHolderInfo) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON redacts the cardholder details when serialized outside the SDK.

```go
func (CreditCardHolderInfo) String() string
```

- **Retornos:** `string`

String redacts the cardholder details.

#### `type CreditCardInfo` (struct)

```go
type CreditCardInfo struct {
	// CreditCardNumber holds the last four digits of the card.
	CreditCardNumber string `json:"creditCardNumber"`
	// CreditCardBrand is the card network brand.
	CreditCardBrand CreditCardBrand `json:"creditCardBrand"`
	// CreditCardToken is the reusable Asaas token for the card, when issued.
	CreditCardToken string `json:"creditCardToken"`
}
```

CreditCardInfo holds masked card details and an optional reusable card token
returned by the Asaas API. Formatting and logging methods redact the token.

**Campos:**

- `CreditCardNumber` (`string`) — tag ``json:"creditCardNumber"``: CreditCardNumber holds the last four digits of the card.
- `CreditCardBrand` (`CreditCardBrand`) — tag ``json:"creditCardBrand"``: CreditCardBrand is the card network brand.
- `CreditCardToken` (`string`) — tag ``json:"creditCardToken"``: CreditCardToken is the reusable Asaas token for the card, when issued.

**Métodos:**

```go
func (CreditCardInfo) Format(f fmt.State, _ rune)
```

- **Parâmetros:** `f fmt.State`, `_ rune`

Format redacts the card token and number for all fmt verbs.

```go
func (CreditCardInfo) GoString() string
```

- **Retornos:** `string`

GoString redacts the card token and number in %#v formatting.

```go
func (CreditCardInfo) LogValue() slog.Value
```

- **Retornos:** `slog.Value`

LogValue redacts the card token and number in structured slog output.

```go
func (CreditCardInfo) String() string
```

- **Retornos:** `string`

String redacts the card token and number.

#### `type CreditCardPreAuthorizationConfig` (struct)

```go
type CreditCardPreAuthorizationConfig struct {
	// DaysToExpire is the number of days before a pre-authorized charge expires.
	DaysToExpire int `json:"daysToExpire"`
}
```

CreditCardPreAuthorizationConfig holds the pre-authorization expiration
settings for credit card charges.

**Campos:**

- `DaysToExpire` (`int`) — tag ``json:"daysToExpire"``: DaysToExpire is the number of days before a pre-authorized charge expires.

#### `type CreditCardThreeDSecure` (struct)

```go
type CreditCardThreeDSecure struct {
	// CallbackURL is the URL to redirect after the 3DS2 challenge completes.
	CallbackURL string `json:"callbackUrl"`
}
```

CreditCardThreeDSecure configures 3DS2 challenge callback settings for card
payments.

**Campos:**

- `CallbackURL` (`string`) — tag ``json:"callbackUrl"``: CallbackURL is the URL to redirect after the 3DS2 challenge completes.

#### `type CreditCardTokenizeRequest` (struct)

```go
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
```

CreditCardTokenizeRequest holds the parameters for tokenizing a credit card
(POST /v3/creditCard/tokenizeCreditCard). Formatting and logging methods
always redact sensitive card and holder data.

**Campos:**

- `Customer` (`string`) — tag ``json:"customer"``: Customer is the unique Asaas customer identifier (required).
- `CreditCard` (`CreditCard`) — tag ``json:"creditCard"``: CreditCard holds the card details to tokenize (required).
- `CreditCardHolderInfo` (`CreditCardHolderInfo`) — tag ``json:"creditCardHolderInfo"``: CreditCardHolderInfo holds the cardholder billing details (required).
- `RemoteIP` (`string`) — tag ``json:"remoteIp"``: RemoteIP is the IP address of the customer submitting the card (required).

**Métodos:**

```go
func (CreditCardTokenizeRequest) Format(f fmt.State, _ rune)
```

- **Parâmetros:** `f fmt.State`, `_ rune`

Format redacts sensitive card and holder fields for all fmt verbs.

```go
func (CreditCardTokenizeRequest) GoString() string
```

- **Retornos:** `string`

GoString redacts sensitive card and holder fields in %#v formatting.

```go
func (CreditCardTokenizeRequest) LogValue() slog.Value
```

- **Retornos:** `slog.Value`

LogValue redacts sensitive card and holder fields in structured slog output.

```go
func (CreditCardTokenizeRequest) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON redacts sensitive card and holder fields when serialized outside the SDK.

```go
func (CreditCardTokenizeRequest) String() string
```

- **Retornos:** `string`

String redacts sensitive card and holder fields.

#### `type CreditCardsService` (struct)

```go
type CreditCardsService struct {
	// client is the parent [Client] used to execute HTTP requests.
	client *Client
}
```

CreditCardsService provides operations for credit card tokenization and
pre-authorization configuration. It is safe for concurrent use.

**Métodos:**

```go
func (s *CreditCardsService) GetPreAuthorizationConfig(ctx context.Context) (CreditCardPreAuthorizationConfig, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `CreditCardPreAuthorizationConfig`, `*Response`, `error`

GetPreAuthorizationConfig retrieves the account's credit card
pre-authorization configuration
(GET /v3/creditCard/preAuthorization/config).

```go
func (s *CreditCardsService) Tokenize(ctx context.Context, in CreditCardTokenizeRequest) (CreditCardInfo, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreditCardTokenizeRequest`
- **Retornos:** `CreditCardInfo`, `*Response`, `error`

Tokenize generates a reusable credit card token for future charges
(POST /v3/creditCard/tokenizeCreditCard). Tokenize is never retried
automatically.

```go
func (s *CreditCardsService) UpdatePreAuthorizationConfig(ctx context.Context, in CreditCardPreAuthorizationConfig) (CreditCardPreAuthorizationConfig, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreditCardPreAuthorizationConfig`
- **Retornos:** `CreditCardPreAuthorizationConfig`, `*Response`, `error`

UpdatePreAuthorizationConfig saves or updates the account's credit card
pre-authorization configuration
(POST /v3/creditCard/preAuthorization/config). It is never retried
automatically.

#### `type Currency` (named)

```go
type Currency string
```

Currency identifies a currency by its three-letter ISO 4217 code.

**Métodos:**

```go
func (c Currency) Decimals() (int, error)
```

- **Retornos:** `int`, `error`

Decimals returns the number of minor-unit decimal places for c.

#### `type Customer` (struct)

```go
type Customer struct {
	// Object is the Asaas resource type ("customer").
	Object string `json:"object"`
	// ID is the unique Asaas identifier for the customer (e.g. "cus_000005401844").
	ID string `json:"id"`
	// DateCreated is the calendar date when the customer was created (YYYY-MM-DD).
	DateCreated Date `json:"dateCreated"`
	// Name is the customer's full or legal name.
	Name string `json:"name"`
	// Email is the customer's primary email address.
	Email string `json:"email"`
	// Phone is the customer's landline phone number.
	Phone string `json:"phone"`
	// MobilePhone is the customer's mobile phone number.
	MobilePhone string `json:"mobilePhone"`
	// Address is the street address of the customer.
	Address string `json:"address"`
	// AddressNumber is the street number of the customer's address.
	AddressNumber string `json:"addressNumber"`
	// Complement is the optional address complement.
	Complement string `json:"complement"`
	// Province is the neighborhood or district of the customer's address.
	Province string `json:"province"`
	// PostalCode is the postal code (CEP) of the customer's address.
	PostalCode string `json:"postalCode"`
	// CPFCNPJ is the customer's CPF or CNPJ document number.
	CPFCNPJ string `json:"cpfCnpj"`
	// PersonType indicates whether the customer is an individual or company.
	PersonType PersonType `json:"personType"`
	// Deleted reports whether the customer has been soft-deleted.
	Deleted bool `json:"deleted"`
	// AdditionalEmails holds extra notification emails separated by commas.
	AdditionalEmails string `json:"additionalEmails"`
	// ExternalReference is the caller's external identifier for the customer.
	ExternalReference string `json:"externalReference"`
	// NotificationDisabled reports whether billing notifications are disabled.
	NotificationDisabled bool `json:"notificationDisabled"`
	// Observations holds free-form notes about the customer.
	Observations string `json:"observations"`
	// ForeignCustomer reports whether the payer is located outside Brazil.
	ForeignCustomer bool `json:"foreignCustomer"`
	// City is the Asaas internal numeric city identifier.
	City int `json:"city"`
	// CityName is the city name of the customer's address.
	CityName string `json:"cityName"`
	// State is the two-letter state abbreviation (UF).
	State string `json:"state"`
	// Country is the country name of the customer.
	Country string `json:"country"`
}
```

Customer represents an Asaas customer resource returned by the API.

**Campos:**

- `Object` (`string`) — tag ``json:"object"``: Object is the Asaas resource type ("customer").
- `ID` (`string`) — tag ``json:"id"``: ID is the unique Asaas identifier for the customer (e.g. "cus_000005401844").
- `DateCreated` (`Date`) — tag ``json:"dateCreated"``: DateCreated is the calendar date when the customer was created (YYYY-MM-DD).
- `Name` (`string`) — tag ``json:"name"``: Name is the customer's full or legal name.
- `Email` (`string`) — tag ``json:"email"``: Email is the customer's primary email address.
- `Phone` (`string`) — tag ``json:"phone"``: Phone is the customer's landline phone number.
- `MobilePhone` (`string`) — tag ``json:"mobilePhone"``: MobilePhone is the customer's mobile phone number.
- `Address` (`string`) — tag ``json:"address"``: Address is the street address of the customer.
- `AddressNumber` (`string`) — tag ``json:"addressNumber"``: AddressNumber is the street number of the customer's address.
- `Complement` (`string`) — tag ``json:"complement"``: Complement is the optional address complement.
- `Province` (`string`) — tag ``json:"province"``: Province is the neighborhood or district of the customer's address.
- `PostalCode` (`string`) — tag ``json:"postalCode"``: PostalCode is the postal code (CEP) of the customer's address.
- `CPFCNPJ` (`string`) — tag ``json:"cpfCnpj"``: CPFCNPJ is the customer's CPF or CNPJ document number.
- `PersonType` (`PersonType`) — tag ``json:"personType"``: PersonType indicates whether the customer is an individual or company.
- `Deleted` (`bool`) — tag ``json:"deleted"``: Deleted reports whether the customer has been soft-deleted.
- `AdditionalEmails` (`string`) — tag ``json:"additionalEmails"``: AdditionalEmails holds extra notification emails separated by commas.
- `ExternalReference` (`string`) — tag ``json:"externalReference"``: ExternalReference is the caller's external identifier for the customer.
- `NotificationDisabled` (`bool`) — tag ``json:"notificationDisabled"``: NotificationDisabled reports whether billing notifications are disabled.
- `Observations` (`string`) — tag ``json:"observations"``: Observations holds free-form notes about the customer.
- `ForeignCustomer` (`bool`) — tag ``json:"foreignCustomer"``: ForeignCustomer reports whether the payer is located outside Brazil.
- `City` (`int`) — tag ``json:"city"``: City is the Asaas internal numeric city identifier.
- `CityName` (`string`) — tag ``json:"cityName"``: CityName is the city name of the customer's address.
- `State` (`string`) — tag ``json:"state"``: State is the two-letter state abbreviation (UF).
- `Country` (`string`) — tag ``json:"country"``: Country is the country name of the customer.

#### `type CustomerCreate` (struct)

```go
type CustomerCreate struct {
	// Name is the customer's full or legal name (required).
	Name string `json:"name"`
	// CPFCNPJ is the customer's CPF or CNPJ document number (required).
	CPFCNPJ string `json:"cpfCnpj"`
	// Email is the customer's primary email address.
	Email *string `json:"email,omitempty"`
	// Phone is the customer's landline phone number.
	Phone *string `json:"phone,omitempty"`
	// MobilePhone is the customer's mobile phone number.
	MobilePhone *string `json:"mobilePhone,omitempty"`
	// Address is the street address of the customer.
	Address *string `json:"address,omitempty"`
	// AddressNumber is the street number of the customer's address.
	AddressNumber *string `json:"addressNumber,omitempty"`
	// Complement is the address complement (up to 255 characters).
	Complement *string `json:"complement,omitempty"`
	// Province is the neighborhood or district of the customer's address.
	Province *string `json:"province,omitempty"`
	// PostalCode is the postal code (CEP) of the customer's address.
	PostalCode *string `json:"postalCode,omitempty"`
	// ExternalReference is the caller's external identifier for the customer.
	ExternalReference *string `json:"externalReference,omitempty"`
	// NotificationDisabled disables billing notifications when set to true.
	NotificationDisabled *bool `json:"notificationDisabled,omitempty"`
	// AdditionalEmails holds extra notification emails separated by commas.
	AdditionalEmails *string `json:"additionalEmails,omitempty"`
	// MunicipalInscription is the customer's municipal tax registration.
	MunicipalInscription *string `json:"municipalInscription,omitempty"`
	// StateInscription is the customer's state tax registration.
	StateInscription *string `json:"stateInscription,omitempty"`
	// Observations holds free-form notes about the customer.
	Observations *string `json:"observations,omitempty"`
	// GroupName associates the customer with a single group by name.
	GroupName *string `json:"groupName,omitempty"`
	// GroupNames associates the customer with up to 20 groups by name.
	GroupNames []string `json:"groupNames,omitempty"`
	// Company is the company name associated with the customer.
	Company *string `json:"company,omitempty"`
	// ForeignCustomer marks the payer as located outside Brazil when true.
	ForeignCustomer *bool `json:"foreignCustomer,omitempty"`
}
```

CustomerCreate holds the parameters for creating a new [Customer].
Optional fields use pointers so callers can distinguish an omitted field
(nil) from an explicit zero or empty value (e.g. new(false) or new("")).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the customer's full or legal name (required).
- `CPFCNPJ` (`string`) — tag ``json:"cpfCnpj"``: CPFCNPJ is the customer's CPF or CNPJ document number (required).
- `Email` (`*string`) — tag ``json:"email,omitempty"``: Email is the customer's primary email address.
- `Phone` (`*string`) — tag ``json:"phone,omitempty"``: Phone is the customer's landline phone number.
- `MobilePhone` (`*string`) — tag ``json:"mobilePhone,omitempty"``: MobilePhone is the customer's mobile phone number.
- `Address` (`*string`) — tag ``json:"address,omitempty"``: Address is the street address of the customer.
- `AddressNumber` (`*string`) — tag ``json:"addressNumber,omitempty"``: AddressNumber is the street number of the customer's address.
- `Complement` (`*string`) — tag ``json:"complement,omitempty"``: Complement is the address complement (up to 255 characters).
- `Province` (`*string`) — tag ``json:"province,omitempty"``: Province is the neighborhood or district of the customer's address.
- `PostalCode` (`*string`) — tag ``json:"postalCode,omitempty"``: PostalCode is the postal code (CEP) of the customer's address.
- `ExternalReference` (`*string`) — tag ``json:"externalReference,omitempty"``: ExternalReference is the caller's external identifier for the customer.
- `NotificationDisabled` (`*bool`) — tag ``json:"notificationDisabled,omitempty"``: NotificationDisabled disables billing notifications when set to true.
- `AdditionalEmails` (`*string`) — tag ``json:"additionalEmails,omitempty"``: AdditionalEmails holds extra notification emails separated by commas.
- `MunicipalInscription` (`*string`) — tag ``json:"municipalInscription,omitempty"``: MunicipalInscription is the customer's municipal tax registration.
- `StateInscription` (`*string`) — tag ``json:"stateInscription,omitempty"``: StateInscription is the customer's state tax registration.
- `Observations` (`*string`) — tag ``json:"observations,omitempty"``: Observations holds free-form notes about the customer.
- `GroupName` (`*string`) — tag ``json:"groupName,omitempty"``: GroupName associates the customer with a single group by name.
- `GroupNames` (`[]string`) — tag ``json:"groupNames,omitempty"``: GroupNames associates the customer with up to 20 groups by name.
- `Company` (`*string`) — tag ``json:"company,omitempty"``: Company is the company name associated with the customer.
- `ForeignCustomer` (`*bool`) — tag ``json:"foreignCustomer,omitempty"``: ForeignCustomer marks the payer as located outside Brazil when true.

#### `type CustomerDeleteResult` (struct)

```go
type CustomerDeleteResult struct {
	// ID is the unique identifier of the deleted customer.
	ID string `json:"id"`
	// Deleted reports whether the customer was removed.
	Deleted bool `json:"deleted"`
}
```

CustomerDeleteResult holds the API confirmation returned when deleting a
[Customer].

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the unique identifier of the deleted customer.
- `Deleted` (`bool`) — tag ``json:"deleted"``: Deleted reports whether the customer was removed.

#### `type CustomerListOptions` (struct)

```go
type CustomerListOptions struct {
	// ListOptions holds pagination parameters (Limit, Offset, MaxPages).
	ListOptions
	// Name filters customers by name.
	Name string
	// Email filters customers by email address.
	Email string
	// CPFCNPJ filters customers by CPF or CNPJ.
	CPFCNPJ string
	// GroupName filters customers belonging to the named group.
	GroupName string
	// ExternalReference filters customers by external system identifier.
	ExternalReference string
}
```

CustomerListOptions configures pagination and filters for listing customers.

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions holds pagination parameters (Limit, Offset, MaxPages).
- `Name` (`string`): Name filters customers by name.
- `Email` (`string`): Email filters customers by email address.
- `CPFCNPJ` (`string`): CPFCNPJ filters customers by CPF or CNPJ.
- `GroupName` (`string`): GroupName filters customers belonging to the named group.
- `ExternalReference` (`string`): ExternalReference filters customers by external system identifier.

#### `type CustomerNotification` (struct)

```go
type CustomerNotification struct {
	// Object is the Asaas resource type ("notification").
	Object string `json:"object"`
	// ID is the unique identifier of the notification rule.
	ID string `json:"id"`
	// Customer is the identifier of the owning customer.
	Customer string `json:"customer"`
	// Enabled reports whether this notification rule is active.
	Enabled bool `json:"enabled"`
	// EmailEnabledForProvider reports whether provider email is enabled.
	EmailEnabledForProvider bool `json:"emailEnabledForProvider"`
	// SMSEnabledForProvider reports whether provider SMS is enabled.
	SMSEnabledForProvider bool `json:"smsEnabledForProvider"`
	// EmailEnabledForCustomer reports whether customer email is enabled.
	EmailEnabledForCustomer bool `json:"emailEnabledForCustomer"`
	// SMSEnabledForCustomer reports whether customer SMS is enabled.
	SMSEnabledForCustomer bool `json:"smsEnabledForCustomer"`
	// PhoneCallEnabledForCustomer reports whether customer voice call is enabled.
	PhoneCallEnabledForCustomer bool `json:"phoneCallEnabledForCustomer"`
	// WhatsAppEnabledForCustomer reports whether customer WhatsApp is enabled.
	WhatsAppEnabledForCustomer bool `json:"whatsappEnabledForCustomer"`
	// Event is the billing event that triggers this notification.
	Event NotificationEvent `json:"event"`
	// ScheduleOffset is the number of days relative to the due date for
	// scheduled events (0, 1, 5, 7, 10, 15, or 30).
	ScheduleOffset int `json:"scheduleOffset"`
	// Deleted reports whether this notification rule was removed.
	Deleted bool `json:"deleted"`
}
```

CustomerNotification represents a notification preference configured for an
Asaas [Customer].

**Campos:**

- `Object` (`string`) — tag ``json:"object"``: Object is the Asaas resource type ("notification").
- `ID` (`string`) — tag ``json:"id"``: ID is the unique identifier of the notification rule.
- `Customer` (`string`) — tag ``json:"customer"``: Customer is the identifier of the owning customer.
- `Enabled` (`bool`) — tag ``json:"enabled"``: Enabled reports whether this notification rule is active.
- `EmailEnabledForProvider` (`bool`) — tag ``json:"emailEnabledForProvider"``: EmailEnabledForProvider reports whether provider email is enabled.
- `SMSEnabledForProvider` (`bool`) — tag ``json:"smsEnabledForProvider"``: SMSEnabledForProvider reports whether provider SMS is enabled.
- `EmailEnabledForCustomer` (`bool`) — tag ``json:"emailEnabledForCustomer"``: EmailEnabledForCustomer reports whether customer email is enabled.
- `SMSEnabledForCustomer` (`bool`) — tag ``json:"smsEnabledForCustomer"``: SMSEnabledForCustomer reports whether customer SMS is enabled.
- `PhoneCallEnabledForCustomer` (`bool`) — tag ``json:"phoneCallEnabledForCustomer"``: PhoneCallEnabledForCustomer reports whether customer voice call is enabled.
- `WhatsAppEnabledForCustomer` (`bool`) — tag ``json:"whatsappEnabledForCustomer"``: WhatsAppEnabledForCustomer reports whether customer WhatsApp is enabled.
- `Event` (`NotificationEvent`) — tag ``json:"event"``: Event is the billing event that triggers this notification.
- `ScheduleOffset` (`int`) — tag ``json:"scheduleOffset"``: ScheduleOffset is the number of days relative to the due date for
- `Deleted` (`bool`) — tag ``json:"deleted"``: Deleted reports whether this notification rule was removed.

#### `type CustomerUpdate` (struct)

```go
type CustomerUpdate struct {
	// Name replaces the customer's full or legal name when non-nil.
	Name *string `json:"name,omitempty"`
	// CPFCNPJ replaces the customer's CPF or CNPJ when non-nil.
	CPFCNPJ *string `json:"cpfCnpj,omitempty"`
	// Email replaces the customer's primary email address when non-nil.
	Email *string `json:"email,omitempty"`
	// Phone replaces the customer's landline phone number when non-nil.
	Phone *string `json:"phone,omitempty"`
	// MobilePhone replaces the customer's mobile phone number when non-nil.
	MobilePhone *string `json:"mobilePhone,omitempty"`
	// Address replaces the street address when non-nil.
	Address *string `json:"address,omitempty"`
	// AddressNumber replaces the street number when non-nil.
	AddressNumber *string `json:"addressNumber,omitempty"`
	// Complement replaces the address complement when non-nil.
	Complement *string `json:"complement,omitempty"`
	// Province replaces the neighborhood or district when non-nil.
	Province *string `json:"province,omitempty"`
	// PostalCode replaces the postal code (CEP) when non-nil.
	PostalCode *string `json:"postalCode,omitempty"`
	// ExternalReference replaces the caller's external identifier when non-nil.
	ExternalReference *string `json:"externalReference,omitempty"`
	// NotificationDisabled toggles billing notifications when non-nil.
	NotificationDisabled *bool `json:"notificationDisabled,omitempty"`
	// AdditionalEmails replaces comma-separated extra emails when non-nil.
	AdditionalEmails *string `json:"additionalEmails,omitempty"`
	// MunicipalInscription replaces the municipal tax registration when non-nil.
	MunicipalInscription *string `json:"municipalInscription,omitempty"`
	// StateInscription replaces the state tax registration when non-nil.
	StateInscription *string `json:"stateInscription,omitempty"`
	// Observations replaces free-form notes when non-nil.
	Observations *string `json:"observations,omitempty"`
	// GroupName replaces the single group association when non-nil.
	GroupName *string `json:"groupName,omitempty"`
	// GroupNames replaces the list of group associations when non-nil.
	GroupNames []string `json:"groupNames,omitempty"`
	// Company replaces the associated company name when non-nil.
	Company *string `json:"company,omitempty"`
	// ForeignCustomer updates the foreign payer flag when non-nil.
	ForeignCustomer *bool `json:"foreignCustomer,omitempty"`
}
```

CustomerUpdate holds the fields to modify on an existing [Customer].
Pointer fields distinguish omitted fields (nil) from explicit zero or empty
values (e.g. new("") or new(false)).

**Campos:**

- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name replaces the customer's full or legal name when non-nil.
- `CPFCNPJ` (`*string`) — tag ``json:"cpfCnpj,omitempty"``: CPFCNPJ replaces the customer's CPF or CNPJ when non-nil.
- `Email` (`*string`) — tag ``json:"email,omitempty"``: Email replaces the customer's primary email address when non-nil.
- `Phone` (`*string`) — tag ``json:"phone,omitempty"``: Phone replaces the customer's landline phone number when non-nil.
- `MobilePhone` (`*string`) — tag ``json:"mobilePhone,omitempty"``: MobilePhone replaces the customer's mobile phone number when non-nil.
- `Address` (`*string`) — tag ``json:"address,omitempty"``: Address replaces the street address when non-nil.
- `AddressNumber` (`*string`) — tag ``json:"addressNumber,omitempty"``: AddressNumber replaces the street number when non-nil.
- `Complement` (`*string`) — tag ``json:"complement,omitempty"``: Complement replaces the address complement when non-nil.
- `Province` (`*string`) — tag ``json:"province,omitempty"``: Province replaces the neighborhood or district when non-nil.
- `PostalCode` (`*string`) — tag ``json:"postalCode,omitempty"``: PostalCode replaces the postal code (CEP) when non-nil.
- `ExternalReference` (`*string`) — tag ``json:"externalReference,omitempty"``: ExternalReference replaces the caller's external identifier when non-nil.
- `NotificationDisabled` (`*bool`) — tag ``json:"notificationDisabled,omitempty"``: NotificationDisabled toggles billing notifications when non-nil.
- `AdditionalEmails` (`*string`) — tag ``json:"additionalEmails,omitempty"``: AdditionalEmails replaces comma-separated extra emails when non-nil.
- `MunicipalInscription` (`*string`) — tag ``json:"municipalInscription,omitempty"``: MunicipalInscription replaces the municipal tax registration when non-nil.
- `StateInscription` (`*string`) — tag ``json:"stateInscription,omitempty"``: StateInscription replaces the state tax registration when non-nil.
- `Observations` (`*string`) — tag ``json:"observations,omitempty"``: Observations replaces free-form notes when non-nil.
- `GroupName` (`*string`) — tag ``json:"groupName,omitempty"``: GroupName replaces the single group association when non-nil.
- `GroupNames` (`[]string`) — tag ``json:"groupNames,omitempty"``: GroupNames replaces the list of group associations when non-nil.
- `Company` (`*string`) — tag ``json:"company,omitempty"``: Company replaces the associated company name when non-nil.
- `ForeignCustomer` (`*bool`) — tag ``json:"foreignCustomer,omitempty"``: ForeignCustomer updates the foreign payer flag when non-nil.

#### `type CustomersService` (struct)

```go
type CustomersService struct {
	// client is the parent [Client] used to execute HTTP requests.
	client *Client
}
```

CustomersService provides methods for managing Asaas customers. It is safe
for concurrent use.

**Métodos:**

```go
func (s *CustomersService) All(ctx context.Context, opts CustomerListOptions) iter.Seq2[Customer, error]
```

- **Parâmetros:** `ctx context.Context`, `opts CustomerListOptions`
- **Retornos:** `iter.Seq2[Customer, error]`

All returns a lazy [iter.Seq2] iterator over all [Customer] resources
matching opts.

```go
func (s *CustomersService) AllNotifications(ctx context.Context, id string, opts ListOptions) iter.Seq2[CustomerNotification, error]
```

- **Parâmetros:** `ctx context.Context`, `id string`, `opts ListOptions`
- **Retornos:** `iter.Seq2[CustomerNotification, error]`

AllNotifications returns a lazy [iter.Seq2] iterator over all
[CustomerNotification] rules configured for customer id.

```go
func (s *CustomersService) Create(ctx context.Context, in CustomerCreate) (Customer, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CustomerCreate`
- **Retornos:** `Customer`, `*Response`, `error`

Create registers a new [Customer] (POST /v3/customers). Because the Asaas API
allows duplicate customers and has no idempotency key, Create is never
retried automatically on network or 5xx errors.

```go
func (s *CustomersService) Delete(ctx context.Context, id string) (CustomerDeleteResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `CustomerDeleteResult`, `*Response`, `error`

Delete removes an existing [Customer] by id (DELETE /v3/customers/{id}).
Delete is never retried automatically.

```go
func (s *CustomersService) Get(ctx context.Context, id string) (Customer, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `Customer`, `*Response`, `error`

Get retrieves a single [Customer] by id (GET /v3/customers/{id}).

```go
func (s *CustomersService) List(ctx context.Context, opts CustomerListOptions) (Page[Customer], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts CustomerListOptions`
- **Retornos:** `Page[Customer]`, `*Response`, `error`

List retrieves a single [Page] of [Customer] resources matching opts
(GET /v3/customers).

```go
func (s *CustomersService) ListNotifications(ctx context.Context, id string, opts ListOptions) (Page[CustomerNotification], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `opts ListOptions`
- **Retornos:** `Page[CustomerNotification]`, `*Response`, `error`

ListNotifications retrieves a single [Page] of [CustomerNotification] rules
configured for customer id (GET /v3/customers/{id}/notifications).

```go
func (s *CustomersService) Restore(ctx context.Context, id string) (Customer, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `Customer`, `*Response`, `error`

Restore restores a previously removed [Customer] by id
(POST /v3/customers/{id}/restore). Restore is never retried automatically.

```go
func (s *CustomersService) Update(ctx context.Context, id string, in CustomerUpdate) (Customer, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `in CustomerUpdate`
- **Retornos:** `Customer`, `*Response`, `error`

Update modifies an existing [Customer] by id (PUT /v3/customers/{id}).
Update is never retried automatically.

#### `type Date` (struct)

```go
type Date struct {
	// year is the four-digit calendar year, from 1 to 9999.
	year int
	// month is the calendar month.
	month time.Month
	// day is the day of the month, validated against the calendar.
	day int
}
```

Date is a calendar date with no time and no time zone, encoded as
"YYYY-MM-DD". The zero value is not a valid date; it represents "no date"
and is distinct from any real date in JSON (null), in text (empty), and in
query values (empty).

**Construtores:**

```go
func DateFromTime(t time.Time) Date
```

- **Parâmetros:** `t time.Time`
- **Retornos:** `Date`

DateFromTime returns the calendar date shown by t in its own location.

```go
func NewDate(year int, month time.Month, day int) (Date, error)
```

- **Parâmetros:** `year int`, `month time.Month`, `day int`
- **Retornos:** `Date`, `error`

NewDate returns the date for the given components, validating the calendar
so that February 30 and month 13 are errors instead of rolling over.

```go
func ParseDate(text string) (Date, error)
```

- **Parâmetros:** `text string`
- **Retornos:** `Date`, `error`

ParseDate parses strict YYYY-MM-DD text. Empty text returns [ErrEmptyDate];
any other malformed or impossible date returns [ErrInvalidDate].

```go
func ParseDateQuery(text string) (Date, error)
```

- **Parâmetros:** `text string`
- **Retornos:** `Date`, `error`

ParseDateQuery parses a URL query value. Empty text returns the zero value
with no error ("parameter absent"); other text must be strict YYYY-MM-DD.

```go
func Today(loc *time.Location) Date
```

- **Parâmetros:** `loc *time.Location`
- **Retornos:** `Date`

Today returns the calendar date of now in loc. A nil loc uses UTC rather
than silently using the host zone.

**Métodos:**

```go
func (d Date) AddDays(n int) Date
```

- **Parâmetros:** `n int`
- **Retornos:** `Date`

AddDays returns d shifted by n days (negative moves back), crossing month
and year boundaries by the calendar. The zero value stays zero, and a
result outside years 1 to 9999 returns the zero value.

```go
func (d Date) AddMonths(n int) Date
```

- **Parâmetros:** `n int`
- **Retornos:** `Date`

AddMonths returns d shifted by n months (negative moves back). When the
target month is shorter, the day clamps to its last day: January 31 plus
one month is February 28 (or 29 in a leap year), and March 31 minus one
month is also the last day of February. The result never rolls into the
following month. The zero value stays zero, and a result outside years 1
to 9999 returns the zero value.

```go
func (d Date) After(other Date) bool
```

- **Parâmetros:** `other Date`
- **Retornos:** `bool`

After reports whether d is after other.

```go
func (d Date) Before(other Date) bool
```

- **Parâmetros:** `other Date`
- **Retornos:** `bool`

Before reports whether d is before other.

```go
func (d Date) Compare(other Date) int
```

- **Parâmetros:** `other Date`
- **Retornos:** `int`

Compare returns -1, 0, or 1 as d is before, equal to, or after other.
The zero value sorts before every valid date.

```go
func (d Date) Day() int
```

- **Retornos:** `int`

Day returns the day of the month of d, or 0 for the zero value.

```go
func (d Date) Equal(other Date) bool
```

- **Parâmetros:** `other Date`
- **Retornos:** `bool`

Equal reports whether d and other are the same calendar date.

```go
func (d Date) In(loc *time.Location) (time.Time, error)
```

- **Parâmetros:** `loc *time.Location`
- **Retornos:** `time.Time`, `error`

In returns midnight at the start of d in loc, so the caller always chooses
the time zone explicitly. The zero value or a nil loc returns an error.

```go
func (d Date) IsValid() bool
```

- **Retornos:** `bool`

IsValid reports whether d is a real calendar date (not the zero value).

```go
func (d Date) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes d as a JSON string, such as "2026-12-31". The zero
value encodes as null, keeping "no date" distinct from a valid date.

```go
func (d Date) MarshalText() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalText encodes d as YYYY-MM-DD, or "" for the zero value.

```go
func (d Date) Month() time.Month
```

- **Retornos:** `time.Month`

Month returns the calendar month of d, or 0 for the zero value.

```go
func (d Date) QueryValue() string
```

- **Retornos:** `string`

QueryValue returns d for a URL query value: YYYY-MM-DD, or "" for the zero
value so callers can omit the parameter when it is empty.

```go
func (d Date) String() string
```

- **Retornos:** `string`

String returns d as YYYY-MM-DD, or "" for the zero value.

```go
func (d *Date) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a JSON string in YYYY-MM-DD form into d. Following
standard encoding/json convention, JSON null is a no-op (leaves d unchanged
and returns nil; on a fresh value field, d remains the invalid zero date).
The empty string decodes to the zero value ("no date"); any other malformed
value returns [ErrInvalidDate].

```go
func (d *Date) UnmarshalText(text []byte) error
```

- **Parâmetros:** `text []byte`
- **Retornos:** `error`

UnmarshalText decodes YYYY-MM-DD text into d. Empty text decodes to the
zero value; other malformed text returns [ErrInvalidDate].

```go
func (d Date) Weekday() time.Weekday
```

- **Retornos:** `time.Weekday`

Weekday returns the day of the week of d, or Sunday for the zero value.
Use [Date.IsValid] first when the distinction matters.

```go
func (d Date) Year() int
```

- **Retornos:** `int`

Year returns the calendar year of d, or 0 for the zero value.

#### `type Decimal` (struct)

```go
type Decimal struct {
	// text is the exact decimal text as received or parsed.
	text string
}
```

Decimal is an exact decimal number with no currency, used for percentages,
rates, and other fractional values the Asaas API documents with more than
two decimal places. It never passes through float64: the received text is
preserved exactly, so "2.500" stays "2.500". The zero value holds no text
and is not a valid decimal; check it with [Decimal.IsZero] on the parsed
value or keep the field as *Decimal to distinguish absence.

**Construtores:**

```go
func ParseDecimal(text string) (Decimal, error)
```

- **Parâmetros:** `text string`
- **Retornos:** `Decimal`, `error`

ParseDecimal parses an exact decimal amount without using floats. It
accepts an optional sign, digits with an optional fraction, and an optional
decimal exponent (for example "0.1", "2.5", "10", "1e-2"). The text is
preserved exactly as given (after trimming spaces) for [Decimal.String].

**Métodos:**

```go
func (d Decimal) Compare(other Decimal) int
```

- **Parâmetros:** `other Decimal`
- **Retornos:** `int`

Compare returns -1, 0, or 1 as d is less than, equal to, or greater than
other. A zero-value Decimal sorts before every valid decimal.

```go
func (d Decimal) Equal(other Decimal) bool
```

- **Parâmetros:** `other Decimal`
- **Retornos:** `bool`

Equal reports whether d and other hold the same numeric value, ignoring
trailing zeros and exponent form ("2.5" equals "2.50").

```go
func (d Decimal) IsZero() bool
```

- **Retornos:** `bool`

IsZero reports whether d holds no value (the zero value) or holds an exact
zero such as "0" or "0.00".

```go
func (d Decimal) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes d as a JSON number with its exact text, such as 2.5.
The zero value encodes as null.

```go
func (d Decimal) MarshalText() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalText encodes d as its exact decimal text.

```go
func (d Decimal) String() string
```

- **Retornos:** `string`

String returns the exact decimal text, such as "2.5" or "2.500". The zero
value returns "".

```go
func (d *Decimal) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a JSON number or string into d, preserving the exact
received text without passing through a float. Following standard
encoding/json convention, JSON null is a no-op (leaves d unchanged and
returns nil; on a fresh value field, d remains the empty zero value). Use
*Decimal when the caller must distinguish an absent or null field from an
explicit zero value.

```go
func (d *Decimal) UnmarshalText(text []byte) error
```

- **Parâmetros:** `text []byte`
- **Retornos:** `error`

UnmarshalText decodes text produced by [Decimal.MarshalText]. Empty text
decodes to the zero value.

#### `type DiscountType` (named)

```go
type DiscountType string
```

DiscountType identifies whether a payment discount is fixed or percentage.

#### `type DownloadMetadata` (struct)

```go
type DownloadMetadata struct {
	// BytesWritten is the exact number of bytes written to the destination.
	BytesWritten int64
	// ContentType is the response Content-Type header value.
	ContentType string
	// Filename is the validated filename parsed from Content-Disposition, or
	// empty when the header is absent or unsafe.
	Filename string
}
```

DownloadMetadata describes a completed streaming file download.

**Campos:**

- `BytesWritten` (`int64`): BytesWritten is the exact number of bytes written to the destination.
- `ContentType` (`string`): ContentType is the response Content-Type header value.
- `Filename` (`string`): Filename is the validated filename parsed from Content-Disposition, or

#### `type DownloadOptions` (struct)

```go
type DownloadOptions struct {
	// MaxBytes is the maximum number of bytes accepted from the response body.
	// When zero or negative, [DefaultDownloadMaxBytes] (50 MiB) is used.
	MaxBytes int64
	// Overwrite allows replacing an existing destination file. When false (the
	// default), saving to an existing path returns [ErrFileExists] without
	// modifying the existing file.
	Overwrite bool
}
```

DownloadOptions configures size limits and overwrite behavior for streaming
binary downloads such as installment payment books.

**Campos:**

- `MaxBytes` (`int64`): MaxBytes is the maximum number of bytes accepted from the response body.
- `Overwrite` (`bool`): Overwrite allows replacing an existing destination file. When false (the

#### `type DunningsService` (struct)

```go
type DunningsService struct {
	// client is the parent [Client] used to execute HTTP requests.
	client *Client
}
```

DunningsService provides operations on Asaas payment dunnings
(/v3/paymentDunnings). It is safe for concurrent use.

**Métodos:**

```go
func (s *DunningsService) All(ctx context.Context, opts PaymentDunningListOptions) iter.Seq2[PaymentDunning, error]
```

- **Parâmetros:** `ctx context.Context`, `opts PaymentDunningListOptions`
- **Retornos:** `iter.Seq2[PaymentDunning, error]`

All returns a lazy [iter.Seq2] iterator over all [PaymentDunning] resources.

```go
func (s *DunningsService) Cancel(ctx context.Context, id string) (PaymentDunning, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `PaymentDunning`, `*Response`, `error`

Cancel cancels a dunning (POST /v3/paymentDunnings/{id}/cancel). It is never
retried automatically.

```go
func (s *DunningsService) Create(ctx context.Context, in PaymentDunningCreate) (PaymentDunning, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in PaymentDunningCreate`
- **Retornos:** `PaymentDunning`, `*Response`, `error`

Create requests a payment dunning as multipart/form-data
(POST /v3/paymentDunnings). Because this operation incurs fees and registers
credit bureau dunning, it is never retried automatically on 5xx or dropped
connections.

```go
func (s *DunningsService) Get(ctx context.Context, id string) (PaymentDunning, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `PaymentDunning`, `*Response`, `error`

Get retrieves a single [PaymentDunning] by id (GET /v3/paymentDunnings/{id}).

```go
func (s *DunningsService) List(ctx context.Context, opts PaymentDunningListOptions) (Page[PaymentDunning], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts PaymentDunningListOptions`
- **Retornos:** `Page[PaymentDunning]`, `*Response`, `error`

List retrieves a [Page] of [PaymentDunning] resources
(GET /v3/paymentDunnings).

```go
func (s *DunningsService) ListAvailablePayments(ctx context.Context, opts ListOptions) (Page[PaymentDunningAvailablePayment], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `Page[PaymentDunningAvailablePayment]`, `*Response`, `error`

ListAvailablePayments lists overdue payments eligible for dunning
(GET /v3/paymentDunnings/paymentsAvailableForDunning).

```go
func (s *DunningsService) ListHistory(ctx context.Context, id string, opts ListOptions) (Page[PaymentDunningHistoryEvent], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `opts ListOptions`
- **Retornos:** `Page[PaymentDunningHistoryEvent]`, `*Response`, `error`

ListHistory lists lifecycle events for dunning id
(GET /v3/paymentDunnings/{id}/history).

```go
func (s *DunningsService) ListPartialPayments(ctx context.Context, id string, opts ListOptions) (Page[PaymentDunningPartialPayment], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `opts ListOptions`
- **Retornos:** `Page[PaymentDunningPartialPayment]`, `*Response`, `error`

ListPartialPayments lists partial payments received for dunning id
(GET /v3/paymentDunnings/{id}/partialPayments).

```go
func (s *DunningsService) ResendDocuments(ctx context.Context, id string, documents []UploadFile) (PaymentDunning, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `documents []UploadFile`
- **Retornos:** `PaymentDunning`, `*Response`, `error`

ResendDocuments uploads replacement supporting documents for dunning id
(POST /v3/paymentDunnings/{id}/documents). It is never retried automatically.

```go
func (s *DunningsService) Simulate(ctx context.Context, paymentID string) (PaymentDunningSimulateResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `paymentID string`
- **Retornos:** `PaymentDunningSimulateResponse`, `*Response`, `error`

Simulate simulates dunning fees for paymentID
(POST /v3/paymentDunnings/simulate). It is never retried automatically.

#### `type Environment` (named)

```go
type Environment string
```

Environment identifies a target Asaas API deployment environment.

**Construtores:**

```go
func ParseEnvironment(raw string) (Environment, error)
```

- **Parâmetros:** `raw string`
- **Retornos:** `Environment`, `error`

ParseEnvironment normalizes and validates raw as an [Environment]. It
accepts "production" and "sandbox" (case-insensitive, surrounding whitespace
ignored) and returns a configuration error listing accepted values otherwise.

**Métodos:**

```go
func (e Environment) BaseURL() string
```

- **Retornos:** `string`

BaseURL returns the base URL associated with e, or the empty string when e
is not a recognized [Environment].

#### `type ErrorItem` (struct)

```go
type ErrorItem struct {
	// Code is the machine-readable error code for this item, if provided.
	Code string
	// Description is the human-readable description for this item, if provided.
	Description string
	// Field is the input field associated with this error, if provided.
	Field string
}
```

ErrorItem represents a single error entry returned in a multi-error API
response payload.

**Campos:**

- `Code` (`string`): Code is the machine-readable error code for this item, if provided.
- `Description` (`string`): Description is the human-readable description for this item, if provided.
- `Field` (`string`): Field is the input field associated with this error, if provided.

#### `type EscrowFinishReason` (named)

```go
type EscrowFinishReason string
```

EscrowFinishReason identifies why a payment escrow hold ended.

#### `type EscrowStatus` (named)

```go
type EscrowStatus string
```

EscrowStatus identifies the state of a payment escrow hold.

#### `type FinanceBalance` (struct)

```go
type FinanceBalance struct {
	// Balance is the current available account balance in BRL.
	Balance Money `json:"balance"`
}
```

FinanceBalance holds the current account balance returned by
GET /v3/finance/balance.

**Campos:**

- `Balance` (`Money`) — tag ``json:"balance"``: Balance is the current available account balance in BRL.

#### `type FinanceService` (struct)

```go
type FinanceService struct {
	// client is the parent [Client] used to execute HTTP requests.
	client *Client
}
```

FinanceService provides account balance, payment/split statistics, and
financial statement operations (/v3/finance and /v3/financialTransactions).
It is safe for concurrent use.

**Métodos:**

```go
func (s *FinanceService) AllTransactions(ctx context.Context, opts FinancialTransactionListOptions) iter.Seq2[FinancialTransaction, error]
```

- **Parâmetros:** `ctx context.Context`, `opts FinancialTransactionListOptions`
- **Retornos:** `iter.Seq2[FinancialTransaction, error]`

AllTransactions returns a lazy [iter.Seq2] iterator over all account
statement entries matching opts.

```go
func (s *FinanceService) Balance(ctx context.Context) (FinanceBalance, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `FinanceBalance`, `*Response`, `error`

Balance retrieves the current available account balance
(GET /v3/finance/balance).

```go
func (s *FinanceService) ListTransactions(ctx context.Context, opts FinancialTransactionListOptions) (Page[FinancialTransaction], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts FinancialTransactionListOptions`
- **Retornos:** `Page[FinancialTransaction]`, `*Response`, `error`

ListTransactions retrieves a [Page] of account statement entries
(GET /v3/financialTransactions).

```go
func (s *FinanceService) PaymentStatistics(ctx context.Context, opts PaymentStatisticsOptions) (PaymentStatistics, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts PaymentStatisticsOptions`
- **Retornos:** `PaymentStatistics`, `*Response`, `error`

PaymentStatistics retrieves aggregated payment statistics matching opts
(GET /v3/finance/payment/statistics).

```go
func (s *FinanceService) SplitStatistics(ctx context.Context) (SplitStatistics, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `SplitStatistics`, `*Response`, `error`

SplitStatistics retrieves pending incoming and outgoing split totals
(GET /v3/finance/split/statistics).

#### `type FinancialTransaction` (struct)

```go
type FinancialTransaction struct {
	// Object is the Asaas resource type ("financialTransaction").
	Object string `json:"object"`
	// ID is the unique transaction identifier.
	ID string `json:"id"`
	// Value is the signed transaction amount in BRL (negative for debits).
	Value Money `json:"value"`
	// Balance is the running account balance after this entry, in BRL.
	Balance Money `json:"balance"`
	// Type is the Asaas financial transaction type code.
	Type string `json:"type"`
	// Date is the entry date (YYYY-MM-DD).
	Date Date `json:"date"`
	// Description is the statement line description.
	Description string `json:"description"`
	// PaymentID is the related payment ID, if any.
	PaymentID string `json:"paymentId"`
	// SplitID is the related split ID, if any.
	SplitID string `json:"splitId"`
	// TransferID is the related transfer ID, if any.
	TransferID string `json:"transferId"`
	// AnticipationID is the related anticipation ID, if any.
	AnticipationID string `json:"anticipationId"`
	// BillID is the related bill payment ID, if any.
	BillID string `json:"billId"`
	// InvoiceID is the related fiscal invoice ID, if any.
	InvoiceID string `json:"invoiceId"`
	// PaymentDunningID is the related dunning ID, if any.
	PaymentDunningID string `json:"paymentDunningId"`
	// CreditBureauReportID is the related credit bureau report ID, if any.
	CreditBureauReportID string `json:"creditBureauReportId"`
}
```

FinancialTransaction represents a single ledger entry from the account
statement (GET /v3/financialTransactions).

**Campos:**

- `Object` (`string`) — tag ``json:"object"``: Object is the Asaas resource type ("financialTransaction").
- `ID` (`string`) — tag ``json:"id"``: ID is the unique transaction identifier.
- `Value` (`Money`) — tag ``json:"value"``: Value is the signed transaction amount in BRL (negative for debits).
- `Balance` (`Money`) — tag ``json:"balance"``: Balance is the running account balance after this entry, in BRL.
- `Type` (`string`) — tag ``json:"type"``: Type is the Asaas financial transaction type code.
- `Date` (`Date`) — tag ``json:"date"``: Date is the entry date (YYYY-MM-DD).
- `Description` (`string`) — tag ``json:"description"``: Description is the statement line description.
- `PaymentID` (`string`) — tag ``json:"paymentId"``: PaymentID is the related payment ID, if any.
- `SplitID` (`string`) — tag ``json:"splitId"``: SplitID is the related split ID, if any.
- `TransferID` (`string`) — tag ``json:"transferId"``: TransferID is the related transfer ID, if any.
- `AnticipationID` (`string`) — tag ``json:"anticipationId"``: AnticipationID is the related anticipation ID, if any.
- `BillID` (`string`) — tag ``json:"billId"``: BillID is the related bill payment ID, if any.
- `InvoiceID` (`string`) — tag ``json:"invoiceId"``: InvoiceID is the related fiscal invoice ID, if any.
- `PaymentDunningID` (`string`) — tag ``json:"paymentDunningId"``: PaymentDunningID is the related dunning ID, if any.
- `CreditBureauReportID` (`string`) — tag ``json:"creditBureauReportId"``: CreditBureauReportID is the related credit bureau report ID, if any.

#### `type FinancialTransactionListOptions` (struct)

```go
type FinancialTransactionListOptions struct {
	// ListOptions holds pagination parameters.
	ListOptions
	// StartDate filters entries on or after this date (YYYY-MM-DD).
	StartDate Date
	// FinishDate filters entries on or before this date (YYYY-MM-DD).
	FinishDate Date
	// Order sets sort direction ("asc" or "desc").
	Order string
}
```

FinancialTransactionListOptions configures pagination and date filters for
GET /v3/financialTransactions.

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions holds pagination parameters.
- `StartDate` (`Date`): StartDate filters entries on or after this date (YYYY-MM-DD).
- `FinishDate` (`Date`): FinishDate filters entries on or before this date (YYYY-MM-DD).
- `Order` (`string`): Order sets sort direction ("asc" or "desc").

#### `type FineType` (named)

```go
type FineType string
```

FineType identifies whether a late-payment fine is fixed or percentage.

#### `type FiscalInfo` (struct)

```go
type FiscalInfo struct {
	// Object is the Asaas resource type ("fiscalInfo").
	Object string `json:"object"`
	// Email is the fiscal contact email.
	Email string `json:"email"`
	// MunicipalInscription is the municipal tax registration.
	MunicipalInscription string `json:"municipalInscription"`
	// SimplesNacional reports whether the company is under Simples Nacional.
	SimplesNacional bool `json:"simplesNacional"`
	// CulturalProjectsPromoter reports cultural project promoter status.
	CulturalProjectsPromoter bool `json:"culturalProjectsPromoter"`
	// CNAE is the primary CNAE code.
	CNAE string `json:"cnae"`
	// SpecialTaxRegime is the special tax regime code.
	SpecialTaxRegime string `json:"specialTaxRegime"`
	// ServiceListItem is the LC 116 service list item.
	ServiceListItem string `json:"serviceListItem"`
	// NBSCode is the default NBS code.
	NBSCode string `json:"nbsCode"`
	// RPSSerie is the RPS series.
	RPSSerie string `json:"rpsSerie"`
	// RPSNumber is the current RPS sequence number.
	RPSNumber int `json:"rpsNumber"`
	// LoteNumber is the current batch number.
	LoteNumber int `json:"loteNumber"`
	// Username is the city hall portal username.
	Username string `json:"username"`
	// PasswordSent reports whether a portal password is stored.
	PasswordSent bool `json:"passwordSent"`
	// AccessTokenSent reports whether an API access token is stored.
	AccessTokenSent bool `json:"accessTokenSent"`
	// CertificateSent reports whether a digital certificate is stored.
	CertificateSent bool `json:"certificateSent"`
	// NationalPortalTaxCalculationRegime is the national portal tax regime.
	NationalPortalTaxCalculationRegime string `json:"nationalPortalTaxCalculationRegime"`
	// ServiceProvisionCityDefaultType is the default city of service provision.
	ServiceProvisionCityDefaultType string `json:"serviceProvisionCityDefaultType"`
	// SimpleNationalIbsCbsTaxRegime is the Simples Nacional IBS/CBS regime.
	SimpleNationalIbsCbsTaxRegime string `json:"simpleNationalIbsCbsTaxRegime"`
	// SimpleNationalType is the Simples Nacional sub-type.
	SimpleNationalType string `json:"simpleNationalType"`
}
```

FiscalInfo represents the account's fiscal configuration
(GET /v3/fiscalInfo/).

**Campos:**

- `Object` (`string`) — tag ``json:"object"``: Object is the Asaas resource type ("fiscalInfo").
- `Email` (`string`) — tag ``json:"email"``: Email is the fiscal contact email.
- `MunicipalInscription` (`string`) — tag ``json:"municipalInscription"``: MunicipalInscription is the municipal tax registration.
- `SimplesNacional` (`bool`) — tag ``json:"simplesNacional"``: SimplesNacional reports whether the company is under Simples Nacional.
- `CulturalProjectsPromoter` (`bool`) — tag ``json:"culturalProjectsPromoter"``: CulturalProjectsPromoter reports cultural project promoter status.
- `CNAE` (`string`) — tag ``json:"cnae"``: CNAE is the primary CNAE code.
- `SpecialTaxRegime` (`string`) — tag ``json:"specialTaxRegime"``: SpecialTaxRegime is the special tax regime code.
- `ServiceListItem` (`string`) — tag ``json:"serviceListItem"``: ServiceListItem is the LC 116 service list item.
- `NBSCode` (`string`) — tag ``json:"nbsCode"``: NBSCode is the default NBS code.
- `RPSSerie` (`string`) — tag ``json:"rpsSerie"``: RPSSerie is the RPS series.
- `RPSNumber` (`int`) — tag ``json:"rpsNumber"``: RPSNumber is the current RPS sequence number.
- `LoteNumber` (`int`) — tag ``json:"loteNumber"``: LoteNumber is the current batch number.
- `Username` (`string`) — tag ``json:"username"``: Username is the city hall portal username.
- `PasswordSent` (`bool`) — tag ``json:"passwordSent"``: PasswordSent reports whether a portal password is stored.
- `AccessTokenSent` (`bool`) — tag ``json:"accessTokenSent"``: AccessTokenSent reports whether an API access token is stored.
- `CertificateSent` (`bool`) — tag ``json:"certificateSent"``: CertificateSent reports whether a digital certificate is stored.
- `NationalPortalTaxCalculationRegime` (`string`) — tag ``json:"nationalPortalTaxCalculationRegime"``: NationalPortalTaxCalculationRegime is the national portal tax regime.
- `ServiceProvisionCityDefaultType` (`string`) — tag ``json:"serviceProvisionCityDefaultType"``: ServiceProvisionCityDefaultType is the default city of service provision.
- `SimpleNationalIbsCbsTaxRegime` (`string`) — tag ``json:"simpleNationalIbsCbsTaxRegime"``: SimpleNationalIbsCbsTaxRegime is the Simples Nacional IBS/CBS regime.
- `SimpleNationalType` (`string`) — tag ``json:"simpleNationalType"``: SimpleNationalType is the Simples Nacional sub-type.

#### `type FiscalInfoCodeItem` (struct)

```go
type FiscalInfoCodeItem struct {
	// Code is the official fiscal code.
	Code string `json:"code"`
	// Description is the official description.
	Description string `json:"description"`
}
```

FiscalInfoCodeItem represents a code/description catalog entry (federal
service codes and operation indicator codes).

**Campos:**

- `Code` (`string`) — tag ``json:"code"``: Code is the official fiscal code.
- `Description` (`string`) — tag ``json:"description"``: Description is the official description.

#### `type FiscalInfoCodeListOptions` (struct)

```go
type FiscalInfoCodeListOptions struct {
	// ListOptions holds pagination parameters.
	ListOptions
	// Code filters by code prefix or exact code.
	Code string
	// Description filters by description text.
	Description string
}
```

FiscalInfoCodeListOptions configures pagination and code/description filters
for federal service codes, operation indicator codes, and tax situation codes.

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions holds pagination parameters.
- `Code` (`string`): Code filters by code prefix or exact code.
- `Description` (`string`): Description filters by description text.

#### `type FiscalInfoMunicipalOptions` (struct)

```go
type FiscalInfoMunicipalOptions struct {
	// AuthenticationType is the required city hall authentication method.
	AuthenticationType string `json:"authenticationType"`
	// SupportsCancellation reports whether online cancellation is supported.
	SupportsCancellation bool `json:"supportsCancellation"`
	// UsesSpecialTaxRegimes reports whether special tax regimes apply.
	UsesSpecialTaxRegimes bool `json:"usesSpecialTaxRegimes"`
	// UsesServiceListItem reports whether LC 116 service list item is used.
	UsesServiceListItem bool `json:"usesServiceListItem"`
	// SpecialTaxRegimesList lists supported special tax regimes.
	SpecialTaxRegimesList []FiscalInfoOptionItem `json:"specialTaxRegimesList"`
	// NationalPortalTaxCalculationRegimeList lists national portal regimes.
	NationalPortalTaxCalculationRegimeList []FiscalInfoOptionItem `json:"nationalPortalTaxCalculationRegimeList"`
	// MunicipalInscriptionHelp provides guidance text.
	MunicipalInscriptionHelp string `json:"municipalInscriptionHelp"`
	// SpecialTaxRegimeHelp provides guidance text.
	SpecialTaxRegimeHelp string `json:"specialTaxRegimeHelp"`
	// ServiceListItemHelp provides guidance text.
	ServiceListItemHelp string `json:"serviceListItemHelp"`
	// DigitalCertificatedHelp provides guidance text.
	DigitalCertificatedHelp string `json:"digitalCertificatedHelp"`
	// AccessTokenHelp provides guidance text.
	AccessTokenHelp string `json:"accessTokenHelp"`
	// MunicipalServiceCodeHelp provides guidance text.
	MunicipalServiceCodeHelp string `json:"municipalServiceCodeHelp"`
	// NationalPortalTaxCalculationRegimeHelp provides guidance text.
	NationalPortalTaxCalculationRegimeHelp string `json:"nationalPortalTaxCalculationRegimeHelp"`
}
```

FiscalInfoMunicipalOptions holds city-specific fiscal issuance requirements
(GET /v3/fiscalInfo/municipalOptions).

**Campos:**

- `AuthenticationType` (`string`) — tag ``json:"authenticationType"``: AuthenticationType is the required city hall authentication method.
- `SupportsCancellation` (`bool`) — tag ``json:"supportsCancellation"``: SupportsCancellation reports whether online cancellation is supported.
- `UsesSpecialTaxRegimes` (`bool`) — tag ``json:"usesSpecialTaxRegimes"``: UsesSpecialTaxRegimes reports whether special tax regimes apply.
- `UsesServiceListItem` (`bool`) — tag ``json:"usesServiceListItem"``: UsesServiceListItem reports whether LC 116 service list item is used.
- `SpecialTaxRegimesList` (`[]FiscalInfoOptionItem`) — tag ``json:"specialTaxRegimesList"``: SpecialTaxRegimesList lists supported special tax regimes.
- `NationalPortalTaxCalculationRegimeList` (`[]FiscalInfoOptionItem`) — tag ``json:"nationalPortalTaxCalculationRegimeList"``: NationalPortalTaxCalculationRegimeList lists national portal regimes.
- `MunicipalInscriptionHelp` (`string`) — tag ``json:"municipalInscriptionHelp"``: MunicipalInscriptionHelp provides guidance text.
- `SpecialTaxRegimeHelp` (`string`) — tag ``json:"specialTaxRegimeHelp"``: SpecialTaxRegimeHelp provides guidance text.
- `ServiceListItemHelp` (`string`) — tag ``json:"serviceListItemHelp"``: ServiceListItemHelp provides guidance text.
- `DigitalCertificatedHelp` (`string`) — tag ``json:"digitalCertificatedHelp"``: DigitalCertificatedHelp provides guidance text.
- `AccessTokenHelp` (`string`) — tag ``json:"accessTokenHelp"``: AccessTokenHelp provides guidance text.
- `MunicipalServiceCodeHelp` (`string`) — tag ``json:"municipalServiceCodeHelp"``: MunicipalServiceCodeHelp provides guidance text.
- `NationalPortalTaxCalculationRegimeHelp` (`string`) — tag ``json:"nationalPortalTaxCalculationRegimeHelp"``: NationalPortalTaxCalculationRegimeHelp provides guidance text.

#### `type FiscalInfoMunicipalService` (struct)

```go
type FiscalInfoMunicipalService struct {
	// ID is the Asaas municipal service identifier.
	ID string `json:"id"`
	// Description is the service description.
	Description string `json:"description"`
	// ISSTax is the ISS percentage rate.
	ISSTax *Decimal `json:"issTax"`
}
```

FiscalInfoMunicipalService represents a municipal service code item.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the Asaas municipal service identifier.
- `Description` (`string`) — tag ``json:"description"``: Description is the service description.
- `ISSTax` (`*Decimal`) — tag ``json:"issTax"``: ISSTax is the ISS percentage rate.

#### `type FiscalInfoNBSCode` (struct)

```go
type FiscalInfoNBSCode struct {
	// NBSCode is the NBS code.
	NBSCode string `json:"nbsCode"`
	// CodeDescription is the combined code and description text.
	CodeDescription string `json:"codeDescription"`
}
```

FiscalInfoNBSCode represents an NBS service code entry.

**Campos:**

- `NBSCode` (`string`) — tag ``json:"nbsCode"``: NBSCode is the NBS code.
- `CodeDescription` (`string`) — tag ``json:"codeDescription"``: CodeDescription is the combined code and description text.

#### `type FiscalInfoNBSCodeListOptions` (struct)

```go
type FiscalInfoNBSCodeListOptions struct {
	// ListOptions holds pagination parameters.
	ListOptions
	// CodeDescription filters NBS codes by codeDescription.
	CodeDescription string
}
```

FiscalInfoNBSCodeListOptions configures pagination and filtering for
GET /v3/fiscalInfo/nbsCodes.

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions holds pagination parameters.
- `CodeDescription` (`string`): CodeDescription filters NBS codes by codeDescription.

#### `type FiscalInfoNationalPortalRequest` (struct)

```go
type FiscalInfoNationalPortalRequest struct {
	// Enabled toggles the national portal integration.
	Enabled bool `json:"enabled"`
}
```

FiscalInfoNationalPortalRequest enables or disables the national NFSe portal
(POST /v3/fiscalInfo/nationalPortal).

**Campos:**

- `Enabled` (`bool`) — tag ``json:"enabled"``: Enabled toggles the national portal integration.

#### `type FiscalInfoNationalPortalResponse` (struct)

```go
type FiscalInfoNationalPortalResponse struct {
	// Success reports whether the setting was updated.
	Success bool `json:"success"`
}
```

FiscalInfoNationalPortalResponse confirms the national portal toggle.

**Campos:**

- `Success` (`bool`) — tag ``json:"success"``: Success reports whether the setting was updated.

#### `type FiscalInfoOptionItem` (struct)

```go
type FiscalInfoOptionItem struct {
	// Label is the human-readable option description.
	Label string `json:"label"`
	// Value is the code sent to the API.
	Value string `json:"value"`
}
```

FiscalInfoOptionItem represents a label/value option in municipal fiscal
settings.

**Campos:**

- `Label` (`string`) — tag ``json:"label"``: Label is the human-readable option description.
- `Value` (`string`) — tag ``json:"value"``: Value is the code sent to the API.

#### `type FiscalInfoPreferences` (struct)

```go
type FiscalInfoPreferences struct {
	// Object is the Asaas resource type, when returned.
	Object string `json:"object,omitempty"`
	// DefaultExtraObservations sets default extra observations on invoices.
	DefaultExtraObservations *string `json:"defaultExtraObservations,omitempty"`
	// EstimatedTaxesType selects how estimated taxes are calculated.
	EstimatedTaxesType *string `json:"estimatedTaxesType,omitempty"`
	// EstimatedTaxesPercentage sets a fixed estimated tax percentage.
	EstimatedTaxesPercentage *Decimal `json:"estimatedTaxesPercentage,omitempty"`
	// RetainedCsrfDescription sets the retained CSRF label.
	RetainedCsrfDescription *string `json:"retainedCsrfDescription,omitempty"`
	// RetainedIncomeTaxDescription sets the retained IR label.
	RetainedIncomeTaxDescription *string `json:"retainedIncomeTaxDescription,omitempty"`
	// RetainedInssDescription sets the retained INSS label.
	RetainedInssDescription *string `json:"retainedInssDescription,omitempty"`
}
```

FiscalInfoPreferences holds default tax preferences returned by
GET/POST /v3/fiscalInfo/preferences.

**Campos:**

- `Object` (`string`) — tag ``json:"object,omitempty"``: Object is the Asaas resource type, when returned.
- `DefaultExtraObservations` (`*string`) — tag ``json:"defaultExtraObservations,omitempty"``: DefaultExtraObservations sets default extra observations on invoices.
- `EstimatedTaxesType` (`*string`) — tag ``json:"estimatedTaxesType,omitempty"``: EstimatedTaxesType selects how estimated taxes are calculated.
- `EstimatedTaxesPercentage` (`*Decimal`) — tag ``json:"estimatedTaxesPercentage,omitempty"``: EstimatedTaxesPercentage sets a fixed estimated tax percentage.
- `RetainedCsrfDescription` (`*string`) — tag ``json:"retainedCsrfDescription,omitempty"``: RetainedCsrfDescription sets the retained CSRF label.
- `RetainedIncomeTaxDescription` (`*string`) — tag ``json:"retainedIncomeTaxDescription,omitempty"``: RetainedIncomeTaxDescription sets the retained IR label.
- `RetainedInssDescription` (`*string`) — tag ``json:"retainedInssDescription,omitempty"``: RetainedInssDescription sets the retained INSS label.

#### `type FiscalInfoPreferencesUpdate` (struct)

```go
type FiscalInfoPreferencesUpdate struct {
	// DefaultExtraObservations sets default extra observations on invoices.
	DefaultExtraObservations *string `json:"defaultExtraObservations,omitempty"`
	// EstimatedTaxesType selects how estimated taxes are calculated.
	EstimatedTaxesType *string `json:"estimatedTaxesType,omitempty"`
	// EstimatedTaxesPercentage sets a fixed estimated tax percentage.
	EstimatedTaxesPercentage *Decimal `json:"estimatedTaxesPercentage,omitempty"`
	// RetainedCsrfDescription sets the retained CSRF label.
	RetainedCsrfDescription *string `json:"retainedCsrfDescription,omitempty"`
	// RetainedIncomeTaxDescription sets the retained IR label.
	RetainedIncomeTaxDescription *string `json:"retainedIncomeTaxDescription,omitempty"`
	// RetainedInssDescription sets the retained INSS label.
	RetainedInssDescription *string `json:"retainedInssDescription,omitempty"`
}
```

FiscalInfoPreferencesUpdate holds writable default tax preferences for
POST /v3/fiscalInfo/preferences (excludes response-only Object).

**Campos:**

- `DefaultExtraObservations` (`*string`) — tag ``json:"defaultExtraObservations,omitempty"``: DefaultExtraObservations sets default extra observations on invoices.
- `EstimatedTaxesType` (`*string`) — tag ``json:"estimatedTaxesType,omitempty"``: EstimatedTaxesType selects how estimated taxes are calculated.
- `EstimatedTaxesPercentage` (`*Decimal`) — tag ``json:"estimatedTaxesPercentage,omitempty"``: EstimatedTaxesPercentage sets a fixed estimated tax percentage.
- `RetainedCsrfDescription` (`*string`) — tag ``json:"retainedCsrfDescription,omitempty"``: RetainedCsrfDescription sets the retained CSRF label.
- `RetainedIncomeTaxDescription` (`*string`) — tag ``json:"retainedIncomeTaxDescription,omitempty"``: RetainedIncomeTaxDescription sets the retained IR label.
- `RetainedInssDescription` (`*string`) — tag ``json:"retainedInssDescription,omitempty"``: RetainedInssDescription sets the retained INSS label.

#### `type FiscalInfoSave` (struct)

```go
type FiscalInfoSave struct {
	// Email is the fiscal contact email (required).
	Email string
	// MunicipalInscription is the municipal tax registration.
	MunicipalInscription *string
	// SimplesNacional toggles Simples Nacional status.
	SimplesNacional *bool
	// CulturalProjectsPromoter toggles cultural project promoter status.
	CulturalProjectsPromoter *bool
	// CNAE sets the CNAE code.
	CNAE *string
	// SpecialTaxRegime sets the special tax regime code.
	SpecialTaxRegime *string
	// ServiceListItem sets the LC 116 service list item.
	ServiceListItem *string
	// NBSCode sets the default NBS code.
	NBSCode *string
	// RPSSerie sets the RPS series.
	RPSSerie *string
	// RPSNumber sets the starting RPS number.
	RPSNumber *int
	// LoteNumber sets the starting batch number.
	LoteNumber *int
	// Username sets the city hall portal username.
	Username *string
	// Password is the city hall portal password wrapped in [Secret].
	Password Secret
	// AccessToken is the city hall API token wrapped in [Secret].
	AccessToken Secret
	// CertificateFile is the optional A1 digital certificate file to upload.
	CertificateFile *UploadFile
	// CertificatePassword is the certificate password wrapped in [Secret].
	CertificatePassword Secret
	// NationalPortalTaxCalculationRegime sets the national portal tax regime.
	NationalPortalTaxCalculationRegime *string
	// ServiceProvisionCityDefaultType sets the default service city type.
	ServiceProvisionCityDefaultType *string
	// SimpleNationalIbsCbsTaxRegime sets the Simples Nacional IBS/CBS regime.
	SimpleNationalIbsCbsTaxRegime *string
	// SimpleNationalType sets the Simples Nacional sub-type.
	SimpleNationalType *string
}
```

FiscalInfoSave holds multipart parameters for creating or updating fiscal
configuration (POST /v3/fiscalInfo/). Sensitive credentials (Password,
AccessToken, CertificatePassword) use [Secret] so they are always redacted.

**Campos:**

- `Email` (`string`): Email is the fiscal contact email (required).
- `MunicipalInscription` (`*string`): MunicipalInscription is the municipal tax registration.
- `SimplesNacional` (`*bool`): SimplesNacional toggles Simples Nacional status.
- `CulturalProjectsPromoter` (`*bool`): CulturalProjectsPromoter toggles cultural project promoter status.
- `CNAE` (`*string`): CNAE sets the CNAE code.
- `SpecialTaxRegime` (`*string`): SpecialTaxRegime sets the special tax regime code.
- `ServiceListItem` (`*string`): ServiceListItem sets the LC 116 service list item.
- `NBSCode` (`*string`): NBSCode sets the default NBS code.
- `RPSSerie` (`*string`): RPSSerie sets the RPS series.
- `RPSNumber` (`*int`): RPSNumber sets the starting RPS number.
- `LoteNumber` (`*int`): LoteNumber sets the starting batch number.
- `Username` (`*string`): Username sets the city hall portal username.
- `Password` (`Secret`): Password is the city hall portal password wrapped in [Secret].
- `AccessToken` (`Secret`): AccessToken is the city hall API token wrapped in [Secret].
- `CertificateFile` (`*UploadFile`): CertificateFile is the optional A1 digital certificate file to upload.
- `CertificatePassword` (`Secret`): CertificatePassword is the certificate password wrapped in [Secret].
- `NationalPortalTaxCalculationRegime` (`*string`): NationalPortalTaxCalculationRegime sets the national portal tax regime.
- `ServiceProvisionCityDefaultType` (`*string`): ServiceProvisionCityDefaultType sets the default service city type.
- `SimpleNationalIbsCbsTaxRegime` (`*string`): SimpleNationalIbsCbsTaxRegime sets the Simples Nacional IBS/CBS regime.
- `SimpleNationalType` (`*string`): SimpleNationalType sets the Simples Nacional sub-type.

#### `type FiscalInfoService` (struct)

```go
type FiscalInfoService struct {
	// client is the parent [Client] used to execute HTTP requests.
	client *Client
}
```

FiscalInfoService provides fiscal configuration and tax catalog operations
(/v3/fiscalInfo). It is safe for concurrent use.

**Métodos:**

```go
func (s *FiscalInfoService) Get(ctx context.Context) (FiscalInfo, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `FiscalInfo`, `*Response`, `error`

Get retrieves the account's fiscal configuration (GET /v3/fiscalInfo/).

```go
func (s *FiscalInfoService) GetMunicipalOptions(ctx context.Context) (FiscalInfoMunicipalOptions, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `FiscalInfoMunicipalOptions`, `*Response`, `error`

GetMunicipalOptions retrieves city-specific fiscal options
(GET /v3/fiscalInfo/municipalOptions).

```go
func (s *FiscalInfoService) GetPreferences(ctx context.Context) (FiscalInfoPreferences, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `FiscalInfoPreferences`, `*Response`, `error`

GetPreferences retrieves default tax preferences
(GET /v3/fiscalInfo/preferences).

```go
func (s *FiscalInfoService) ListFederalServiceCodes(ctx context.Context, opts FiscalInfoCodeListOptions) (Page[FiscalInfoCodeItem], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts FiscalInfoCodeListOptions`
- **Retornos:** `Page[FiscalInfoCodeItem]`, `*Response`, `error`

ListFederalServiceCodes lists federal service codes
(GET /v3/fiscalInfo/federalServiceCodes).

```go
func (s *FiscalInfoService) ListNBSCodes(ctx context.Context, opts FiscalInfoNBSCodeListOptions) (Page[FiscalInfoNBSCode], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts FiscalInfoNBSCodeListOptions`
- **Retornos:** `Page[FiscalInfoNBSCode]`, `*Response`, `error`

ListNBSCodes lists NBS codes (GET /v3/fiscalInfo/nbsCodes).

```go
func (s *FiscalInfoService) ListOperationIndicatorCodes(ctx context.Context, opts FiscalInfoCodeListOptions) (Page[FiscalInfoCodeItem], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts FiscalInfoCodeListOptions`
- **Retornos:** `Page[FiscalInfoCodeItem]`, `*Response`, `error`

ListOperationIndicatorCodes lists operation indicator codes
(GET /v3/fiscalInfo/operationIndicatorCodes).

```go
func (s *FiscalInfoService) ListServices(ctx context.Context, opts FiscalInfoServicesListOptions) (Page[FiscalInfoMunicipalService], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts FiscalInfoServicesListOptions`
- **Retornos:** `Page[FiscalInfoMunicipalService]`, `*Response`, `error`

ListServices lists municipal services (GET /v3/fiscalInfo/services).

```go
func (s *FiscalInfoService) ListTaxClassificationCodes(ctx context.Context, opts FiscalInfoTaxClassificationListOptions) (Page[FiscalInfoTaxClassificationCode], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts FiscalInfoTaxClassificationListOptions`
- **Retornos:** `Page[FiscalInfoTaxClassificationCode]`, `*Response`, `error`

ListTaxClassificationCodes lists tax classification codes
(GET /v3/fiscalInfo/taxClassificationCodes).

```go
func (s *FiscalInfoService) ListTaxSituationCodes(ctx context.Context, opts FiscalInfoCodeListOptions) (Page[FiscalInfoTaxSituationCode], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts FiscalInfoCodeListOptions`
- **Retornos:** `Page[FiscalInfoTaxSituationCode]`, `*Response`, `error`

ListTaxSituationCodes lists tax situation codes
(GET /v3/fiscalInfo/taxSituationCodes).

```go
func (s *FiscalInfoService) Save(ctx context.Context, in FiscalInfoSave) (FiscalInfo, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in FiscalInfoSave`
- **Retornos:** `FiscalInfo`, `*Response`, `error`

Save creates or updates fiscal configuration as multipart/form-data
(POST /v3/fiscalInfo/). It is never retried automatically.

```go
func (s *FiscalInfoService) UpdateNationalPortal(ctx context.Context, in FiscalInfoNationalPortalRequest) (FiscalInfoNationalPortalResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in FiscalInfoNationalPortalRequest`
- **Retornos:** `FiscalInfoNationalPortalResponse`, `*Response`, `error`

UpdateNationalPortal configures whether the national NFSe portal is enabled
(POST /v3/fiscalInfo/nationalPortal). It is never retried automatically.

```go
func (s *FiscalInfoService) UpdatePreferences(ctx context.Context, in FiscalInfoPreferencesUpdate) (FiscalInfoPreferences, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in FiscalInfoPreferencesUpdate`
- **Retornos:** `FiscalInfoPreferences`, `*Response`, `error`

UpdatePreferences updates default tax preferences
(POST /v3/fiscalInfo/preferences). It is never retried automatically.

#### `type FiscalInfoServicesListOptions` (struct)

```go
type FiscalInfoServicesListOptions struct {
	// ListOptions holds pagination parameters.
	ListOptions
	// Description filters municipal services by description text.
	Description string
}
```

FiscalInfoServicesListOptions configures pagination and filtering for
GET /v3/fiscalInfo/services.

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions holds pagination parameters.
- `Description` (`string`): Description filters municipal services by description text.

#### `type FiscalInfoTaxClassificationCode` (struct)

```go
type FiscalInfoTaxClassificationCode struct {
	// Code is the classification code.
	Code string `json:"code"`
	// Description is the description.
	Description string `json:"description"`
	// TaxRegimeType is the applicable tax regime.
	TaxRegimeType string `json:"taxRegimeType"`
	// EffectiveStartDate is the start date.
	EffectiveStartDate string `json:"effectiveStartDate"`
	// ExpirationDate is the expiration date.
	ExpirationDate string `json:"expirationDate"`
	// IsSubjectRegularTaxation reports regular taxation applicability.
	IsSubjectRegularTaxation bool `json:"isSubjectRegularTaxation"`
	// CBSPercentage is the CBS percentage.
	CBSPercentage *Decimal `json:"cbsPercentage"`
	// CBSTaxReductionPercentage is the CBS reduction percentage.
	CBSTaxReductionPercentage *Decimal `json:"cbsTaxReductionPercentage"`
	// IBSTaxReductionPercentage is the IBS reduction percentage.
	IBSTaxReductionPercentage *Decimal `json:"ibsTaxReductionPercentage"`
	// MunicipalIBSTaxPercentage is the municipal IBS percentage.
	MunicipalIBSTaxPercentage *Decimal `json:"municipalIbsTaxPercentage"`
	// StateIBSTaxPercentage is the state IBS percentage.
	StateIBSTaxPercentage *Decimal `json:"stateIbsTaxPercentage"`
	// TaxSituation holds the linked tax situation metadata.
	TaxSituation *FiscalInfoTaxSituationCode `json:"taxSituation"`
}
```

FiscalInfoTaxClassificationCode represents a fiscal tax classification code.

**Campos:**

- `Code` (`string`) — tag ``json:"code"``: Code is the classification code.
- `Description` (`string`) — tag ``json:"description"``: Description is the description.
- `TaxRegimeType` (`string`) — tag ``json:"taxRegimeType"``: TaxRegimeType is the applicable tax regime.
- `EffectiveStartDate` (`string`) — tag ``json:"effectiveStartDate"``: EffectiveStartDate is the start date.
- `ExpirationDate` (`string`) — tag ``json:"expirationDate"``: ExpirationDate is the expiration date.
- `IsSubjectRegularTaxation` (`bool`) — tag ``json:"isSubjectRegularTaxation"``: IsSubjectRegularTaxation reports regular taxation applicability.
- `CBSPercentage` (`*Decimal`) — tag ``json:"cbsPercentage"``: CBSPercentage is the CBS percentage.
- `CBSTaxReductionPercentage` (`*Decimal`) — tag ``json:"cbsTaxReductionPercentage"``: CBSTaxReductionPercentage is the CBS reduction percentage.
- `IBSTaxReductionPercentage` (`*Decimal`) — tag ``json:"ibsTaxReductionPercentage"``: IBSTaxReductionPercentage is the IBS reduction percentage.
- `MunicipalIBSTaxPercentage` (`*Decimal`) — tag ``json:"municipalIbsTaxPercentage"``: MunicipalIBSTaxPercentage is the municipal IBS percentage.
- `StateIBSTaxPercentage` (`*Decimal`) — tag ``json:"stateIbsTaxPercentage"``: StateIBSTaxPercentage is the state IBS percentage.
- `TaxSituation` (`*FiscalInfoTaxSituationCode`) — tag ``json:"taxSituation"``: TaxSituation holds the linked tax situation metadata.

#### `type FiscalInfoTaxClassificationListOptions` (struct)

```go
type FiscalInfoTaxClassificationListOptions struct {
	// ListOptions holds pagination parameters.
	ListOptions
	// Code filters by code prefix or exact code.
	Code string
	// Description filters by description text.
	Description string
	// TaxSituationCode filters tax classification codes by taxSituationCode.
	TaxSituationCode string
}
```

FiscalInfoTaxClassificationListOptions configures pagination and filtering
for GET /v3/fiscalInfo/taxClassificationCodes.

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions holds pagination parameters.
- `Code` (`string`): Code filters by code prefix or exact code.
- `Description` (`string`): Description filters by description text.
- `TaxSituationCode` (`string`): TaxSituationCode filters tax classification codes by taxSituationCode.

#### `type FiscalInfoTaxSituationCode` (struct)

```go
type FiscalInfoTaxSituationCode struct {
	// Code is the tax situation code.
	Code string `json:"code"`
	// Description is the description.
	Description string `json:"description"`
	// IsSubjectToIbsCbsTaxation reports IBS/CBS applicability.
	IsSubjectToIbsCbsTaxation bool `json:"isSubjectToIbsCbsTaxation"`
	// IsBaseReductionPercentApplicable reports base reduction applicability.
	IsBaseReductionPercentApplicable bool `json:"isBaseReductionPercentApplicable"`
	// IsDefermentApplicable reports deferment applicability.
	IsDefermentApplicable bool `json:"isDefermentApplicable"`
}
```

FiscalInfoTaxSituationCode represents a fiscal tax situation code entry.

**Campos:**

- `Code` (`string`) — tag ``json:"code"``: Code is the tax situation code.
- `Description` (`string`) — tag ``json:"description"``: Description is the description.
- `IsSubjectToIbsCbsTaxation` (`bool`) — tag ``json:"isSubjectToIbsCbsTaxation"``: IsSubjectToIbsCbsTaxation reports IBS/CBS applicability.
- `IsBaseReductionPercentApplicable` (`bool`) — tag ``json:"isBaseReductionPercentApplicable"``: IsBaseReductionPercentApplicable reports base reduction applicability.
- `IsDefermentApplicable` (`bool`) — tag ``json:"isDefermentApplicable"``: IsDefermentApplicable reports deferment applicability.

#### `type Installment` (struct)

```go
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
```

Installment represents an Asaas installment plan returned by the API.

**Campos:**

- `Object` (`string`) — tag ``json:"object"``: Object is the Asaas resource type ("installment").
- `ID` (`string`) — tag ``json:"id"``: ID is the unique installment identifier.
- `Value` (`Money`) — tag ``json:"value"``: Value is the total installment plan amount in BRL.
- `NetValue` (`*Money`) — tag ``json:"netValue"``: NetValue is the net amount credited after Asaas fees, in BRL.
- `PaymentValue` (`*Money`) — tag ``json:"paymentValue"``: PaymentValue is the amount of each individual parcel in BRL.
- `InstallmentCount` (`int`) — tag ``json:"installmentCount"``: InstallmentCount is the total number of parcels.
- `BillingType` (`BillingType`) — tag ``json:"billingType"``: BillingType is the payment method for the installment plan.
- `PaymentDate` (`Date`) — tag ``json:"paymentDate"``: PaymentDate is the settlement date (YYYY-MM-DD), when paid.
- `Description` (`string`) — tag ``json:"description"``: Description is the installment description.
- `ExpirationDay` (`int`) — tag ``json:"expirationDay"``: ExpirationDay is the day of the month parcels fall due.
- `DateCreated` (`Date`) — tag ``json:"dateCreated"``: DateCreated is the creation date (YYYY-MM-DD).
- `Customer` (`string`) — tag ``json:"customer"``: Customer is the unique customer identifier.
- `PaymentLink` (`string`) — tag ``json:"paymentLink"``: PaymentLink is the originating payment link identifier, if any.
- `CheckoutSession` (`string`) — tag ``json:"checkoutSession"``: CheckoutSession is the associated checkout session identifier, if any.
- `TransactionReceiptURL` (`string`) — tag ``json:"transactionReceiptUrl"``: TransactionReceiptURL is the URL to the payment receipt, when available.
- `Chargeback` (`*PaymentChargeback`) — tag ``json:"chargeback"``: Chargeback holds chargeback details when a dispute exists.
- `CreditCard` (`*CreditCardInfo`) — tag ``json:"creditCard"``: CreditCard holds masked card details for card installments.
- `Deleted` (`bool`) — tag ``json:"deleted"``: Deleted reports whether the installment plan was removed.
- `Refunds` (`[]InstallmentRefund`) — tag ``json:"refunds"``: Refunds lists refunds performed on this installment plan.
- `ThreeDSecureChallengeURL` (`string`) — tag ``json:"threeDSecureChallengeUrl"``: ThreeDSecureChallengeURL is the 3DS2 challenge URL when required.

#### `type InstallmentCreate` (struct)

```go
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
```

InstallmentCreate holds parameters for creating an installment plan
(POST /v3/installments).

**Campos:**

- `InstallmentCount` (`int`) — tag ``json:"installmentCount"``: InstallmentCount is the number of parcels (required).
- `Customer` (`string`) — tag ``json:"customer"``: Customer is the unique Asaas customer identifier (required).
- `Value` (`*Money`) — tag ``json:"value,omitempty"``: Value is the per-parcel amount in BRL (use Value or TotalValue).
- `TotalValue` (`*Money`) — tag ``json:"totalValue,omitempty"``: TotalValue is the total installment plan amount in BRL (use Value or TotalValue).
- `BillingType` (`BillingType`) — tag ``json:"billingType"``: BillingType is the payment method (required).
- `DueDate` (`Date`) — tag ``json:"dueDate"``: DueDate is the due date of the first parcel in YYYY-MM-DD (required).
- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description is the installment description.
- `PostalService` (`*bool`) — tag ``json:"postalService,omitempty"``: PostalService enables mailing bank slips via Correios when true.
- `DaysAfterDueDateToRegistrationCancellation` (`*int`) — tag ``json:"daysAfterDueDateToRegistrationCancellation,omitempty"``: DaysAfterDueDateToRegistrationCancellation cancels unpaid boletos after N days.
- `PaymentExternalReference` (`*string`) — tag ``json:"paymentExternalReference,omitempty"``: PaymentExternalReference sets the external reference on generated payments.
- `Discount` (`*PaymentDiscount`) — tag ``json:"discount,omitempty"``: Discount configures early-payment discount rules.
- `Interest` (`*PaymentInterest`) — tag ``json:"interest,omitempty"``: Interest configures monthly late-payment interest.
- `Fine` (`*PaymentFine`) — tag ``json:"fine,omitempty"``: Fine configures late-payment fine.
- `Splits` (`[]InstallmentSplitRequest`) — tag ``json:"splits,omitempty"``: Splits configures split destinations across the installment plan.

#### `type InstallmentCreateWithCreditCard` (struct)

```go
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
```

InstallmentCreateWithCreditCard holds parameters for creating a credit card
installment plan (POST /v3/installments/). Formatting and logging methods
redact sensitive card, token, and holder data.

**Campos:**

- `InstallmentCount` (`int`) — tag ``json:"installmentCount"``: InstallmentCount is the number of parcels (required).
- `Customer` (`string`) — tag ``json:"customer"``: Customer is the unique Asaas customer identifier (required).
- `Value` (`*Money`) — tag ``json:"value,omitempty"``: Value is the per-parcel amount in BRL.
- `TotalValue` (`*Money`) — tag ``json:"totalValue,omitempty"``: TotalValue is the total installment plan amount in BRL.
- `BillingType` (`BillingType`) — tag ``json:"billingType"``: BillingType is the payment method, typically [BillingTypeCreditCard] (required).
- `DueDate` (`Date`) — tag ``json:"dueDate"``: DueDate is the due date of the first parcel in YYYY-MM-DD (required).
- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description is the installment description.
- `PostalService` (`*bool`) — tag ``json:"postalService,omitempty"``: PostalService enables mailing via Correios when true.
- `DaysAfterDueDateToRegistrationCancellation` (`*int`) — tag ``json:"daysAfterDueDateToRegistrationCancellation,omitempty"``: DaysAfterDueDateToRegistrationCancellation cancels unpaid charges after N days.
- `PaymentExternalReference` (`*string`) — tag ``json:"paymentExternalReference,omitempty"``: PaymentExternalReference sets the external reference on generated payments.
- `Discount` (`*PaymentDiscount`) — tag ``json:"discount,omitempty"``: Discount configures early-payment discount rules.
- `Interest` (`*PaymentInterest`) — tag ``json:"interest,omitempty"``: Interest configures monthly late-payment interest.
- `Fine` (`*PaymentFine`) — tag ``json:"fine,omitempty"``: Fine configures late-payment fine.
- `Splits` (`[]InstallmentSplitRequest`) — tag ``json:"splits,omitempty"``: Splits configures split destinations.
- `CreditCard` (`*CreditCard`) — tag ``json:"creditCard,omitempty"``: CreditCard holds raw credit card details when not using CreditCardToken.
- `CreditCardHolderInfo` (`*CreditCardHolderInfo`) — tag ``json:"creditCardHolderInfo,omitempty"``: CreditCardHolderInfo holds cardholder billing details when not using CreditCardToken.
- `CreditCardToken` (`*string`) — tag ``json:"creditCardToken,omitempty"``: CreditCardToken charges a previously tokenized card.
- `AuthorizeOnly` (`*bool`) — tag ``json:"authorizeOnly,omitempty"``: AuthorizeOnly pre-authorizes the card without capturing immediately when true.
- `RemoteIP` (`string`) — tag ``json:"remoteIp"``: RemoteIP is the customer IP address (required).
- `ThreeDSecure` (`*CreditCardThreeDSecure`) — tag ``json:"threeDSecure,omitempty"``: ThreeDSecure configures 3DS2 challenge callback settings.
- `DeviceInfo` (`*CreditCardDeviceInfo`) — tag ``json:"deviceInfo,omitempty"``: DeviceInfo holds browser telemetry for 3DS2 authentication.

**Métodos:**

```go
func (InstallmentCreateWithCreditCard) Format(f fmt.State, _ rune)
```

- **Parâmetros:** `f fmt.State`, `_ rune`

Format redacts sensitive card, token, and holder fields for all fmt verbs.

```go
func (InstallmentCreateWithCreditCard) GoString() string
```

- **Retornos:** `string`

GoString redacts sensitive card, token, and holder fields in %#v formatting.

```go
func (InstallmentCreateWithCreditCard) LogValue() slog.Value
```

- **Retornos:** `slog.Value`

LogValue redacts sensitive card, token, and holder fields in slog output.

```go
func (InstallmentCreateWithCreditCard) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON redacts sensitive card, token, and holder fields outside the SDK.

```go
func (InstallmentCreateWithCreditCard) String() string
```

- **Retornos:** `string`

String redacts sensitive card, token, and holder fields.

#### `type InstallmentDeletePaymentsResult` (struct)

```go
type InstallmentDeletePaymentsResult struct {
	// ID is the installment identifier.
	ID string `json:"id"`
	// Deleted reports whether pending payments were canceled.
	Deleted bool `json:"deleted"`
	// DeletedPayments lists the individual canceled payments.
	DeletedPayments []InstallmentPaymentDeleted `json:"deletedPayments"`
}
```

InstallmentDeletePaymentsResult holds the confirmation returned by
DELETE /v3/installments/{id}/payments.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the installment identifier.
- `Deleted` (`bool`) — tag ``json:"deleted"``: Deleted reports whether pending payments were canceled.
- `DeletedPayments` (`[]InstallmentPaymentDeleted`) — tag ``json:"deletedPayments"``: DeletedPayments lists the individual canceled payments.

#### `type InstallmentDeleteResult` (struct)

```go
type InstallmentDeleteResult struct {
	// ID is the unique identifier of the deleted installment plan.
	ID string `json:"id"`
	// Deleted reports whether the installment plan was removed.
	Deleted bool `json:"deleted"`
}
```

InstallmentDeleteResult holds the confirmation returned when deleting an
installment plan.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the unique identifier of the deleted installment plan.
- `Deleted` (`bool`) — tag ``json:"deleted"``: Deleted reports whether the installment plan was removed.

#### `type InstallmentListPaymentsOptions` (struct)

```go
type InstallmentListPaymentsOptions struct {
	// ListOptions holds pagination parameters (Limit, Offset, MaxPages).
	ListOptions
	// Status filters the installment's payments by status.
	Status PaymentStatus
}
```

InstallmentListPaymentsOptions configures filtering and pagination for
GET /v3/installments/{id}/payments.

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions holds pagination parameters (Limit, Offset, MaxPages).
- `Status` (`PaymentStatus`): Status filters the installment's payments by status.

#### `type InstallmentPaymentBookOptions` (struct)

```go
type InstallmentPaymentBookOptions struct {
	// Sort sets the field to sort parcels by (for example "dueDate").
	Sort string
	// Order sets the sort direction ("asc" or "desc").
	Order string
	// Download configures maximum download size and overwrite behavior.
	Download DownloadOptions
}
```

InstallmentPaymentBookOptions configures sorting and download limits for
GET /v3/installments/{id}/paymentBook.

**Campos:**

- `Sort` (`string`): Sort sets the field to sort parcels by (for example "dueDate").
- `Order` (`string`): Order sets the sort direction ("asc" or "desc").
- `Download` (`DownloadOptions`): Download configures maximum download size and overwrite behavior.

#### `type InstallmentPaymentDeleted` (struct)

```go
type InstallmentPaymentDeleted struct {
	// ID is the payment identifier.
	ID string `json:"id"`
	// Deleted reports whether this parcel was removed.
	Deleted bool `json:"deleted"`
	// InstallmentNumber is the 1-based parcel index.
	InstallmentNumber int `json:"installmentNumber"`
}
```

InstallmentPaymentDeleted describes an individual parcel removed by
DELETE /v3/installments/{id}/payments.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the payment identifier.
- `Deleted` (`bool`) — tag ``json:"deleted"``: Deleted reports whether this parcel was removed.
- `InstallmentNumber` (`int`) — tag ``json:"installmentNumber"``: InstallmentNumber is the 1-based parcel index.

**Métodos:**

```go
func (d *InstallmentPaymentDeleted) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes [InstallmentPaymentDeleted], accepting installmentNumber
as either a JSON integer or a quoted string (the Asaas OpenAPI schema types
it as string while its example is an integer).

#### `type InstallmentRefund` (struct)

```go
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
```

InstallmentRefund represents a refund record attached to an [Installment].

**Campos:**

- `DateCreated` (`string`) — tag ``json:"dateCreated"``: DateCreated is the refund creation timestamp ("YYYY-MM-DD HH:MM:SS").
- `Status` (`RefundStatus`) — tag ``json:"status"``: Status is the refund processing status.
- `Value` (`*Money`) — tag ``json:"value"``: Value is the refunded amount in BRL.
- `EndToEndIdentifier` (`string`) — tag ``json:"endToEndIdentifier"``: EndToEndIdentifier is the Pix end-to-end identifier, when applicable.
- `Description` (`string`) — tag ``json:"description"``: Description is the refund reason or note.
- `EffectiveDate` (`string`) — tag ``json:"effectiveDate"``: EffectiveDate is the timestamp when the refund became effective.
- `TransactionReceiptURL` (`string`) — tag ``json:"transactionReceiptUrl"``: TransactionReceiptURL is the URL to the refund receipt, when available.
- `RefundedSplits` (`[]PaymentRefundedSplit`) — tag ``json:"refundedSplits"``: RefundedSplits lists splits reversed by this refund.
- `PaymentID` (`string`) — tag ``json:"paymentId"``: PaymentID is the identifier of the refunded installment charge.

#### `type InstallmentRefundRequest` (struct)

```go
type InstallmentRefundRequest struct {
	// Value is the optional partial refund amount in BRL. Omit for a full refund.
	Value *Money `json:"value,omitempty"`
}
```

InstallmentRefundRequest holds parameters for refunding an installment plan
(POST /v3/installments/{id}/refund).

**Campos:**

- `Value` (`*Money`) — tag ``json:"value,omitempty"``: Value is the optional partial refund amount in BRL. Omit for a full refund.

#### `type InstallmentSplit` (struct)

```go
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
```

InstallmentSplit represents a split returned by PUT /v3/installments/{id}/splits.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the unique split identifier.
- `WalletID` (`string`) — tag ``json:"walletId"``: WalletID is the destination Asaas wallet identifier.
- `FixedValue` (`*Money`) — tag ``json:"fixedValue"``: FixedValue is the fixed split amount in BRL, when configured.
- `PercentualValue` (`*Decimal`) — tag ``json:"percentualValue"``: PercentualValue is the percentage split rate, when configured.
- `TotalValue` (`*Money`) — tag ``json:"totalValue"``: TotalValue is the effective split amount in BRL.
- `CancellationReason` (`SplitCancellationReason`) — tag ``json:"cancellationReason"``: CancellationReason explains why the split was canceled, if applicable.
- `Status` (`SplitStatus`) — tag ``json:"status"``: Status is the current split status.
- `ExternalReference` (`string`) — tag ``json:"externalReference"``: ExternalReference is the caller's external identifier.
- `Description` (`string`) — tag ``json:"description"``: Description is a free-form note about the split.
- `InstallmentNumber` (`*int`) — tag ``json:"installmentNumber"``: InstallmentNumber is the specific parcel number, when restricted.

#### `type InstallmentSplitRequest` (struct)

```go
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
```

InstallmentSplitRequest configures a split rule on an installment plan.

**Campos:**

- `WalletID` (`string`) — tag ``json:"walletId"``: WalletID is the destination Asaas wallet identifier (required).
- `FixedValue` (`*Money`) — tag ``json:"fixedValue,omitempty"``: FixedValue sets a fixed BRL amount per parcel.
- `PercentualValue` (`*Decimal`) — tag ``json:"percentualValue,omitempty"``: PercentualValue sets a percentage of the net parcel value.
- `TotalFixedValue` (`*Money`) — tag ``json:"totalFixedValue,omitempty"``: TotalFixedValue sets a total fixed BRL amount across all parcels.
- `ExternalReference` (`*string`) — tag ``json:"externalReference,omitempty"``: ExternalReference is the caller's external identifier for the split.
- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description is a free-form note about the split.
- `InstallmentNumber` (`*int`) — tag ``json:"installmentNumber,omitempty"``: InstallmentNumber restricts the split to a specific parcel number.

#### `type InstallmentUpdateSplitsRequest` (struct)

```go
type InstallmentUpdateSplitsRequest struct {
	// Splits replaces the split configuration of the installment plan.
	Splits []InstallmentSplitRequest `json:"splits"`
}
```

InstallmentUpdateSplitsRequest holds the replacement split list for
PUT /v3/installments/{id}/splits.

**Campos:**

- `Splits` (`[]InstallmentSplitRequest`) — tag ``json:"splits"``: Splits replaces the split configuration of the installment plan.

#### `type InstallmentUpdateSplitsResult` (struct)

```go
type InstallmentUpdateSplitsResult struct {
	// Splits is the active split list after the update.
	Splits []InstallmentSplit `json:"splits"`
}
```

InstallmentUpdateSplitsResult holds the updated splits returned by
PUT /v3/installments/{id}/splits.

**Campos:**

- `Splits` (`[]InstallmentSplit`) — tag ``json:"splits"``: Splits is the active split list after the update.

#### `type InstallmentsService` (struct)

```go
type InstallmentsService struct {
	// client is the parent [Client] used to execute HTTP requests.
	client *Client
}
```

InstallmentsService provides operations on Asaas installment plans
(/v3/installments). It is safe for concurrent use.

**Métodos:**

```go
func (s *InstallmentsService) All(ctx context.Context, opts ListOptions) iter.Seq2[Installment, error]
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `iter.Seq2[Installment, error]`

All returns a lazy [iter.Seq2] iterator over all [Installment] resources.

```go
func (s *InstallmentsService) AllPayments(ctx context.Context, id string, opts InstallmentListPaymentsOptions) iter.Seq2[Payment, error]
```

- **Parâmetros:** `ctx context.Context`, `id string`, `opts InstallmentListPaymentsOptions`
- **Retornos:** `iter.Seq2[Payment, error]`

AllPayments returns a lazy [iter.Seq2] iterator over all [Payment] parcels
belonging to installment id.

```go
func (s *InstallmentsService) Create(ctx context.Context, in InstallmentCreate) (Installment, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in InstallmentCreate`
- **Retornos:** `Installment`, `*Response`, `error`

Create creates a new installment plan (POST /v3/installments). Create is
never retried automatically.

```go
func (s *InstallmentsService) CreateWithCreditCard(ctx context.Context, in InstallmentCreateWithCreditCard) (Installment, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in InstallmentCreateWithCreditCard`
- **Retornos:** `Installment`, `*Response`, `error`

CreateWithCreditCard creates a credit card installment plan
(POST /v3/installments/). It is never retried automatically.

```go
func (s *InstallmentsService) Delete(ctx context.Context, id string) (InstallmentDeleteResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `InstallmentDeleteResult`, `*Response`, `error`

Delete removes an installment plan (DELETE /v3/installments/{id}). It is
never retried automatically.

```go
func (s *InstallmentsService) DeletePayments(ctx context.Context, id string) (InstallmentDeletePaymentsResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `InstallmentDeletePaymentsResult`, `*Response`, `error`

DeletePayments cancels all pending or overdue payments of installment id
(DELETE /v3/installments/{id}/payments). It is never retried automatically.

```go
func (s *InstallmentsService) Get(ctx context.Context, id string) (Installment, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `Installment`, `*Response`, `error`

Get retrieves a single [Installment] by id (GET /v3/installments/{id}).

```go
func (s *InstallmentsService) List(ctx context.Context, opts ListOptions) (Page[Installment], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `Page[Installment]`, `*Response`, `error`

List retrieves a [Page] of [Installment] resources (GET /v3/installments).

```go
func (s *InstallmentsService) ListPayments(ctx context.Context, id string, opts InstallmentListPaymentsOptions) (Page[Payment], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `opts InstallmentListPaymentsOptions`
- **Retornos:** `Page[Payment]`, `*Response`, `error`

ListPayments retrieves a [Page] of [Payment] parcels belonging to installment
id (GET /v3/installments/{id}/payments).

```go
func (s *InstallmentsService) PaymentBook(ctx context.Context, id string, opts InstallmentPaymentBookOptions, dst io.Writer) (DownloadMetadata, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `opts InstallmentPaymentBookOptions`, `dst io.Writer`
- **Retornos:** `DownloadMetadata`, `*Response`, `error`

PaymentBook streams the installment payment book PDF into dst without
buffering the entire file in memory (GET /v3/installments/{id}/paymentBook).

```go
func (s *InstallmentsService) Refund(ctx context.Context, id string, in InstallmentRefundRequest) (Installment, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `in InstallmentRefundRequest`
- **Retornos:** `Installment`, `*Response`, `error`

Refund refunds an installment plan in full or partially
(POST /v3/installments/{id}/refund). It is never retried automatically.

```go
func (s *InstallmentsService) SavePaymentBook(ctx context.Context, id string, opts InstallmentPaymentBookOptions, destPath string) (DownloadMetadata, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `opts InstallmentPaymentBookOptions`, `destPath string`
- **Retornos:** `DownloadMetadata`, `*Response`, `error`

SavePaymentBook streams the installment payment book PDF atomically into
destPath (GET /v3/installments/{id}/paymentBook).

```go
func (s *InstallmentsService) UpdateSplits(ctx context.Context, id string, in InstallmentUpdateSplitsRequest) (InstallmentUpdateSplitsResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `in InstallmentUpdateSplitsRequest`
- **Retornos:** `InstallmentUpdateSplitsResult`, `*Response`, `error`

UpdateSplits replaces the split configuration of installment id
(PUT /v3/installments/{id}/splits). It is never retried automatically.

#### `type Invoice` (alias)

```go
type Invoice = SubscriptionInvoice
```

Invoice represents a standalone fiscal invoice (/v3/invoices), sharing the
exact same structure as [SubscriptionInvoice].

#### `type InvoiceCancelRequest` (struct)

```go
type InvoiceCancelRequest struct {
	// CancelOnlyOnAsaas cancels only in Asaas without notifying the city hall.
	CancelOnlyOnAsaas *bool `json:"cancelOnlyOnAsaas,omitempty"`
}
```

InvoiceCancelRequest holds options for canceling an invoice
(POST /v3/invoices/{id}/cancel).

**Campos:**

- `CancelOnlyOnAsaas` (`*bool`) — tag ``json:"cancelOnlyOnAsaas,omitempty"``: CancelOnlyOnAsaas cancels only in Asaas without notifying the city hall.

#### `type InvoiceCreate` (struct)

```go
type InvoiceCreate struct {
	// Payment links the invoice to a payment identifier.
	Payment *string `json:"payment,omitempty"`
	// Installment links the invoice to an installment identifier.
	Installment *string `json:"installment,omitempty"`
	// Customer is the customer identifier (for standalone invoices).
	Customer *string `json:"customer,omitempty"`
	// ServiceDescription describes the billed service (required).
	ServiceDescription string `json:"serviceDescription"`
	// Observations holds notes printed on the invoice (required).
	Observations string `json:"observations"`
	// ExternalReference is the caller's external identifier.
	ExternalReference *string `json:"externalReference,omitempty"`
	// Value is the invoice gross amount in BRL (required).
	Value Money `json:"value"`
	// Deductions is the deductions amount in BRL (required).
	Deductions Money `json:"deductions"`
	// EffectiveDate is the scheduled issuance date in YYYY-MM-DD (required).
	EffectiveDate Date `json:"effectiveDate"`
	// MunicipalServiceID is the Asaas municipal service identifier.
	MunicipalServiceID *string `json:"municipalServiceId,omitempty"`
	// MunicipalServiceCode is the municipal service code.
	MunicipalServiceCode *string `json:"municipalServiceCode,omitempty"`
	// MunicipalServiceName is the municipal service description (required).
	MunicipalServiceName string `json:"municipalServiceName"`
	// UpdatePayment updates the linked payment value when true.
	UpdatePayment *bool `json:"updatePayment,omitempty"`
	// Taxes configures invoice tax rates (required).
	Taxes InvoiceTaxesInput `json:"taxes"`
}
```

InvoiceCreate holds parameters for scheduling a fiscal invoice
(POST /v3/invoices).

**Campos:**

- `Payment` (`*string`) — tag ``json:"payment,omitempty"``: Payment links the invoice to a payment identifier.
- `Installment` (`*string`) — tag ``json:"installment,omitempty"``: Installment links the invoice to an installment identifier.
- `Customer` (`*string`) — tag ``json:"customer,omitempty"``: Customer is the customer identifier (for standalone invoices).
- `ServiceDescription` (`string`) — tag ``json:"serviceDescription"``: ServiceDescription describes the billed service (required).
- `Observations` (`string`) — tag ``json:"observations"``: Observations holds notes printed on the invoice (required).
- `ExternalReference` (`*string`) — tag ``json:"externalReference,omitempty"``: ExternalReference is the caller's external identifier.
- `Value` (`Money`) — tag ``json:"value"``: Value is the invoice gross amount in BRL (required).
- `Deductions` (`Money`) — tag ``json:"deductions"``: Deductions is the deductions amount in BRL (required).
- `EffectiveDate` (`Date`) — tag ``json:"effectiveDate"``: EffectiveDate is the scheduled issuance date in YYYY-MM-DD (required).
- `MunicipalServiceID` (`*string`) — tag ``json:"municipalServiceId,omitempty"``: MunicipalServiceID is the Asaas municipal service identifier.
- `MunicipalServiceCode` (`*string`) — tag ``json:"municipalServiceCode,omitempty"``: MunicipalServiceCode is the municipal service code.
- `MunicipalServiceName` (`string`) — tag ``json:"municipalServiceName"``: MunicipalServiceName is the municipal service description (required).
- `UpdatePayment` (`*bool`) — tag ``json:"updatePayment,omitempty"``: UpdatePayment updates the linked payment value when true.
- `Taxes` (`InvoiceTaxesInput`) — tag ``json:"taxes"``: Taxes configures invoice tax rates (required).

#### `type InvoiceEstimatedTaxInfo` (struct)

```go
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
```

InvoiceEstimatedTaxInfo holds IBPT estimated tax percentages returned on
fiscal invoices (shared by subscriptions and fiscal invoices).

**Campos:**

- `ExpirationDate` (`Date`) — tag ``json:"expirationDate,omitempty"``: ExpirationDate is the IBPT table expiration date (YYYY-MM-DD).
- `FederalPercentage` (`*Decimal`) — tag ``json:"federalPercentage,omitempty"``: FederalPercentage is the estimated federal tax percentage.
- `StatePercentage` (`*Decimal`) — tag ``json:"statePercentage,omitempty"``: StatePercentage is the estimated state tax percentage.
- `MunicipalPercentage` (`*Decimal`) — tag ``json:"municipalPercentage,omitempty"``: MunicipalPercentage is the estimated municipal tax percentage.
- `SinglePercentage` (`*Decimal`) — tag ``json:"singlePercentage,omitempty"``: SinglePercentage is the combined single tax percentage.
- `IBPTKey` (`string`) — tag ``json:"ibptKey,omitempty"``: IBPTKey is the IBPT table key.
- `Source` (`string`) — tag ``json:"source,omitempty"``: Source is the estimated tax data source.
- `Type` (`string`) — tag ``json:"type,omitempty"``: Type is the estimated tax classification type.

#### `type InvoiceListOptions` (struct)

```go
type InvoiceListOptions struct {
	// ListOptions holds pagination parameters.
	ListOptions
	// EffectiveDateFrom filters by effectiveDate[Ge].
	EffectiveDateFrom Date
	// EffectiveDateTo filters by effectiveDate[Le].
	EffectiveDateTo Date
	// Payment filters by payment identifier.
	Payment string
	// Installment filters by installment identifier.
	Installment string
	// ExternalReference filters by external reference.
	ExternalReference string
	// Status filters by invoice status.
	Status InvoiceStatus
	// Customer filters by customer identifier.
	Customer string
}
```

InvoiceListOptions configures pagination and filters for GET /v3/invoices.

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions holds pagination parameters.
- `EffectiveDateFrom` (`Date`): EffectiveDateFrom filters by effectiveDate[Ge].
- `EffectiveDateTo` (`Date`): EffectiveDateTo filters by effectiveDate[Le].
- `Payment` (`string`): Payment filters by payment identifier.
- `Installment` (`string`): Installment filters by installment identifier.
- `ExternalReference` (`string`): ExternalReference filters by external reference.
- `Status` (`InvoiceStatus`): Status filters by invoice status.
- `Customer` (`string`): Customer filters by customer identifier.

#### `type InvoiceRealEstateInfo` (struct)

```go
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
```

InvoiceRealEstateInfo holds real-estate fiscal metadata used in invoice
taxes (shared by subscriptions and fiscal invoices).

**Campos:**

- `CIBCode` (`*string`) — tag ``json:"cibCode,omitempty"``: CIBCode is the real-estate CIB code.
- `FiscalPropertyRegistration` (`*string`) — tag ``json:"fiscalPropertyRegistration,omitempty"``: FiscalPropertyRegistration is the municipal property registration.
- `Address` (`*string`) — tag ``json:"address,omitempty"``: Address is the property street address.
- `AddressNumber` (`*string`) — tag ``json:"addressNumber,omitempty"``: AddressNumber is the property street number.
- `Complement` (`*string`) — tag ``json:"complement,omitempty"``: Complement is the property address complement.
- `Province` (`*string`) — tag ``json:"province,omitempty"``: Province is the property neighborhood.
- `PostalCode` (`*string`) — tag ``json:"postalCode,omitempty"``: PostalCode is the property postal code (CEP).
- `City` (`*int64`) — tag ``json:"city,omitempty"``: City is the Asaas numeric city identifier.

#### `type InvoiceStatus` (named)

```go
type InvoiceStatus string
```

InvoiceStatus identifies the fiscal invoice status filter for listing
payments.

#### `type InvoiceTaxes` (alias)

```go
type InvoiceTaxes = SubscriptionInvoiceTaxes
```

InvoiceTaxes aliases [SubscriptionInvoiceTaxes] so subscriptions and
standalone fiscal invoices share the exact same response tax structure.

#### `type InvoiceTaxesInput` (struct)

```go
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
```

InvoiceTaxesInput configures tax rates when creating or updating standalone
fiscal invoices (extends [SubscriptionInvoiceTaxesInput] with
ReferencedInvoiceAccessKeyList and excludes response-only IBS/CBS/IBPT fields).

**Campos:**

- `RetainISS` (`bool`) — tag ``json:"retainIss"``: RetainISS reports whether ISS is retained by the customer.
- `ISS` (`Decimal`) — tag ``json:"iss"``: ISS is the municipal service tax percentage.
- `COFINS` (`Decimal`) — tag ``json:"cofins"``: COFINS is the COFINS tax percentage.
- `CSLL` (`Decimal`) — tag ``json:"csll"``: CSLL is the CSLL tax percentage.
- `INSS` (`Decimal`) — tag ``json:"inss"``: INSS is the INSS tax percentage.
- `IR` (`Decimal`) — tag ``json:"ir"``: IR is the income tax retention percentage.
- `PIS` (`Decimal`) — tag ``json:"pis"``: PIS is the PIS tax percentage.
- `NBSCode` (`*string`) — tag ``json:"nbsCode,omitempty"``: NBSCode is the optional NBS service code.
- `FederalServiceTaxCode` (`*string`) — tag ``json:"federalServiceTaxCode,omitempty"``: FederalServiceTaxCode is the optional federal service tax code.
- `OperationCofins` (`*Decimal`) — tag ``json:"operationCofins,omitempty"``: OperationCofins is the operation-level COFINS percentage.
- `OperationIndicatorCode` (`*string`) — tag ``json:"operationIndicatorCode,omitempty"``: OperationIndicatorCode is the fiscal operation indicator code.
- `OperationPis` (`*Decimal`) — tag ``json:"operationPis,omitempty"``: OperationPis is the operation-level PIS percentage.
- `OperationTypeCode` (`*int`) — tag ``json:"operationTypeCode,omitempty"``: OperationTypeCode is the numeric operation type code.
- `PisCofinsRetentionType` (`*string`) — tag ``json:"pisCofinsRetentionType,omitempty"``: PisCofinsRetentionType is the PIS/COFINS retention type code.
- `PisCofinsTaxStatus` (`*string`) — tag ``json:"pisCofinsTaxStatus,omitempty"``: PisCofinsTaxStatus is the PIS/COFINS tax status code.
- `RealEstateInfo` (`*InvoiceRealEstateInfo`) — tag ``json:"realEstateInfo,omitempty"``: RealEstateInfo holds optional real-estate fiscal metadata.
- `TaxClassificationCode` (`*string`) — tag ``json:"taxClassificationCode,omitempty"``: TaxClassificationCode is the fiscal tax classification code.
- `TaxSituationCode` (`*string`) — tag ``json:"taxSituationCode,omitempty"``: TaxSituationCode is the fiscal tax situation code.
- `ReferencedInvoiceAccessKeyList` (`[]string`) — tag ``json:"referencedInvoiceAccessKeyList,omitempty"``: ReferencedInvoiceAccessKeyList lists referenced NF-e access keys.

#### `type InvoiceUpdate` (struct)

```go
type InvoiceUpdate struct {
	// ServiceDescription replaces the service description when non-nil.
	ServiceDescription *string `json:"serviceDescription,omitempty"`
	// Observations replaces notes when non-nil.
	Observations *string `json:"observations,omitempty"`
	// ExternalReference replaces external reference when non-nil.
	ExternalReference *string `json:"externalReference,omitempty"`
	// Value updates the gross amount in BRL when non-nil.
	Value *Money `json:"value,omitempty"`
	// Deductions updates deductions in BRL when non-nil.
	Deductions *Money `json:"deductions,omitempty"`
	// EffectiveDate updates the effective date when non-nil.
	EffectiveDate *Date `json:"effectiveDate,omitempty"`
	// UpdatePayment updates the linked payment when non-nil.
	UpdatePayment *bool `json:"updatePayment,omitempty"`
	// Taxes updates tax rates when non-nil.
	Taxes *InvoiceTaxesInput `json:"taxes,omitempty"`
}
```

InvoiceUpdate holds fields to modify on a scheduled fiscal invoice
(PUT /v3/invoices/{id}).

**Campos:**

- `ServiceDescription` (`*string`) — tag ``json:"serviceDescription,omitempty"``: ServiceDescription replaces the service description when non-nil.
- `Observations` (`*string`) — tag ``json:"observations,omitempty"``: Observations replaces notes when non-nil.
- `ExternalReference` (`*string`) — tag ``json:"externalReference,omitempty"``: ExternalReference replaces external reference when non-nil.
- `Value` (`*Money`) — tag ``json:"value,omitempty"``: Value updates the gross amount in BRL when non-nil.
- `Deductions` (`*Money`) — tag ``json:"deductions,omitempty"``: Deductions updates deductions in BRL when non-nil.
- `EffectiveDate` (`*Date`) — tag ``json:"effectiveDate,omitempty"``: EffectiveDate updates the effective date when non-nil.
- `UpdatePayment` (`*bool`) — tag ``json:"updatePayment,omitempty"``: UpdatePayment updates the linked payment when non-nil.
- `Taxes` (`*InvoiceTaxesInput`) — tag ``json:"taxes,omitempty"``: Taxes updates tax rates when non-nil.

#### `type InvoicesService` (struct)

```go
type InvoicesService struct {
	// client is the parent [Client] used to execute HTTP requests.
	client *Client
}
```

InvoicesService provides operations on Asaas fiscal invoices (/v3/invoices).
It is safe for concurrent use.

**Métodos:**

```go
func (s *InvoicesService) All(ctx context.Context, opts InvoiceListOptions) iter.Seq2[Invoice, error]
```

- **Parâmetros:** `ctx context.Context`, `opts InvoiceListOptions`
- **Retornos:** `iter.Seq2[Invoice, error]`

All returns a lazy [iter.Seq2] iterator over all [Invoice] resources.

```go
func (s *InvoicesService) Authorize(ctx context.Context, id string) (Invoice, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `Invoice`, `*Response`, `error`

Authorize immediately issues a scheduled fiscal invoice
(POST /v3/invoices/{id}/authorize). It is never retried automatically.

```go
func (s *InvoicesService) Cancel(ctx context.Context, id string, in InvoiceCancelRequest) (Invoice, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `in InvoiceCancelRequest`
- **Retornos:** `Invoice`, `*Response`, `error`

Cancel cancels a fiscal invoice (POST /v3/invoices/{id}/cancel). It is never
retried automatically.

```go
func (s *InvoicesService) Create(ctx context.Context, in InvoiceCreate) (Invoice, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in InvoiceCreate`
- **Retornos:** `Invoice`, `*Response`, `error`

Create schedules a new fiscal invoice (POST /v3/invoices). It is never
retried automatically.

```go
func (s *InvoicesService) Get(ctx context.Context, id string) (Invoice, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `Invoice`, `*Response`, `error`

Get retrieves a single [Invoice] by id (GET /v3/invoices/{id}).

```go
func (s *InvoicesService) List(ctx context.Context, opts InvoiceListOptions) (Page[Invoice], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts InvoiceListOptions`
- **Retornos:** `Page[Invoice]`, `*Response`, `error`

List retrieves a [Page] of [Invoice] resources (GET /v3/invoices).

```go
func (s *InvoicesService) Update(ctx context.Context, id string, in InvoiceUpdate) (Invoice, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `in InvoiceUpdate`
- **Retornos:** `Invoice`, `*Response`, `error`

Update modifies a scheduled fiscal invoice (PUT /v3/invoices/{id}). It is
never retried automatically.

#### `type LeanPayment` (struct)

```go
type LeanPayment struct {
	// Object is the Asaas resource type ("payment").
	Object string `json:"object"`
	// ID is the unique Asaas payment identifier.
	ID string `json:"id"`
	// DateCreated is the calendar date when the charge was created (YYYY-MM-DD).
	DateCreated Date `json:"dateCreated"`
	// CustomerID is the unique identifier of the billed customer.
	CustomerID string `json:"customerId"`
	// SubscriptionID is the owning subscription identifier, if any.
	SubscriptionID string `json:"subscriptionId"`
	// InstallmentID is the owning installment identifier, if any.
	InstallmentID string `json:"installmentId"`
	// PaymentLinkID is the originating payment link identifier, if any.
	PaymentLinkID string `json:"paymentLinkId"`
	// Value is the gross charge amount in BRL.
	Value Money `json:"value"`
	// NetValue is the net amount credited after Asaas fees, in BRL.
	NetValue *Money `json:"netValue"`
	// OriginalValue is the original charge amount before adjustments, in BRL.
	OriginalValue *Money `json:"originalValue"`
	// InterestValue is the accrued interest and fine amount, in BRL.
	InterestValue *Money `json:"interestValue"`
	// Description is the charge description.
	Description string `json:"description"`
	// BillingType is the payment method for this charge.
	BillingType BillingType `json:"billingType"`
	// CreditCard holds masked card details when created with a credit card.
	CreditCard *CreditCardInfo `json:"creditCard"`
	// CanBePaidAfterDueDate reports whether the boleto can be paid after due date.
	CanBePaidAfterDueDate bool `json:"canBePaidAfterDueDate"`
	// PixTransactionID is the associated Pix transaction identifier, if any.
	PixTransactionID string `json:"pixTransactionId"`
	// Status is the current payment lifecycle status.
	Status PaymentStatus `json:"status"`
	// DueDate is the current due date of the charge (YYYY-MM-DD).
	DueDate Date `json:"dueDate"`
	// OriginalDueDate is the original due date of the charge (YYYY-MM-DD).
	OriginalDueDate Date `json:"originalDueDate"`
	// PaymentDate is the date the payment was confirmed (YYYY-MM-DD).
	PaymentDate Date `json:"paymentDate"`
	// CustomerPaymentDate is the date the customer paid (YYYY-MM-DD).
	CustomerPaymentDate Date `json:"customerPaymentDate"`
	// InstallmentNumber is the 1-based installment index when part of an installment.
	InstallmentNumber *int `json:"installmentNumber"`
	// ExternalReference is the caller's external identifier.
	ExternalReference string `json:"externalReference"`
	// Deleted reports whether the charge was soft-deleted.
	Deleted bool `json:"deleted"`
	// Anticipated reports whether the charge was anticipated.
	Anticipated bool `json:"anticipated"`
	// Anticipable reports whether the charge is eligible for anticipation.
	Anticipable bool `json:"anticipable"`
	// CreditDate is the date funds were credited (YYYY-MM-DD).
	CreditDate Date `json:"creditDate"`
	// ConfirmedDate is the date the payment was confirmed (YYYY-MM-DD).
	ConfirmedDate Date `json:"confirmedDate"`
	// TransactionReceiptURL is the URL to the payment receipt, when available.
	TransactionReceiptURL string `json:"transactionReceiptUrl"`
	// DuplicatedPaymentID is the identifier of a duplicated charge, if any.
	DuplicatedPaymentID string `json:"duplicatedPaymentId"`
	// Discount holds early-payment discount settings.
	Discount *PaymentDiscount `json:"discount"`
	// Fine holds late-payment fine settings.
	Fine *PaymentFine `json:"fine"`
	// Interest holds late-payment monthly interest settings.
	Interest *PaymentInterest `json:"interest"`
	// PostalService reports whether the bank slip is mailed via Correios.
	PostalService bool `json:"postalService"`
	// ThreeDSecureChallengeURL is the 3DS2 challenge URL when required.
	ThreeDSecureChallengeURL string `json:"threeDSecureChallengeUrl"`
}
```

LeanPayment represents the summarized payment payload returned by
/v3/lean/payments endpoints.

**Campos:**

- `Object` (`string`) — tag ``json:"object"``: Object is the Asaas resource type ("payment").
- `ID` (`string`) — tag ``json:"id"``: ID is the unique Asaas payment identifier.
- `DateCreated` (`Date`) — tag ``json:"dateCreated"``: DateCreated is the calendar date when the charge was created (YYYY-MM-DD).
- `CustomerID` (`string`) — tag ``json:"customerId"``: CustomerID is the unique identifier of the billed customer.
- `SubscriptionID` (`string`) — tag ``json:"subscriptionId"``: SubscriptionID is the owning subscription identifier, if any.
- `InstallmentID` (`string`) — tag ``json:"installmentId"``: InstallmentID is the owning installment identifier, if any.
- `PaymentLinkID` (`string`) — tag ``json:"paymentLinkId"``: PaymentLinkID is the originating payment link identifier, if any.
- `Value` (`Money`) — tag ``json:"value"``: Value is the gross charge amount in BRL.
- `NetValue` (`*Money`) — tag ``json:"netValue"``: NetValue is the net amount credited after Asaas fees, in BRL.
- `OriginalValue` (`*Money`) — tag ``json:"originalValue"``: OriginalValue is the original charge amount before adjustments, in BRL.
- `InterestValue` (`*Money`) — tag ``json:"interestValue"``: InterestValue is the accrued interest and fine amount, in BRL.
- `Description` (`string`) — tag ``json:"description"``: Description is the charge description.
- `BillingType` (`BillingType`) — tag ``json:"billingType"``: BillingType is the payment method for this charge.
- `CreditCard` (`*CreditCardInfo`) — tag ``json:"creditCard"``: CreditCard holds masked card details when created with a credit card.
- `CanBePaidAfterDueDate` (`bool`) — tag ``json:"canBePaidAfterDueDate"``: CanBePaidAfterDueDate reports whether the boleto can be paid after due date.
- `PixTransactionID` (`string`) — tag ``json:"pixTransactionId"``: PixTransactionID is the associated Pix transaction identifier, if any.
- `Status` (`PaymentStatus`) — tag ``json:"status"``: Status is the current payment lifecycle status.
- `DueDate` (`Date`) — tag ``json:"dueDate"``: DueDate is the current due date of the charge (YYYY-MM-DD).
- `OriginalDueDate` (`Date`) — tag ``json:"originalDueDate"``: OriginalDueDate is the original due date of the charge (YYYY-MM-DD).
- `PaymentDate` (`Date`) — tag ``json:"paymentDate"``: PaymentDate is the date the payment was confirmed (YYYY-MM-DD).
- `CustomerPaymentDate` (`Date`) — tag ``json:"customerPaymentDate"``: CustomerPaymentDate is the date the customer paid (YYYY-MM-DD).
- `InstallmentNumber` (`*int`) — tag ``json:"installmentNumber"``: InstallmentNumber is the 1-based installment index when part of an installment.
- `ExternalReference` (`string`) — tag ``json:"externalReference"``: ExternalReference is the caller's external identifier.
- `Deleted` (`bool`) — tag ``json:"deleted"``: Deleted reports whether the charge was soft-deleted.
- `Anticipated` (`bool`) — tag ``json:"anticipated"``: Anticipated reports whether the charge was anticipated.
- `Anticipable` (`bool`) — tag ``json:"anticipable"``: Anticipable reports whether the charge is eligible for anticipation.
- `CreditDate` (`Date`) — tag ``json:"creditDate"``: CreditDate is the date funds were credited (YYYY-MM-DD).
- `ConfirmedDate` (`Date`) — tag ``json:"confirmedDate"``: ConfirmedDate is the date the payment was confirmed (YYYY-MM-DD).
- `TransactionReceiptURL` (`string`) — tag ``json:"transactionReceiptUrl"``: TransactionReceiptURL is the URL to the payment receipt, when available.
- `DuplicatedPaymentID` (`string`) — tag ``json:"duplicatedPaymentId"``: DuplicatedPaymentID is the identifier of a duplicated charge, if any.
- `Discount` (`*PaymentDiscount`) — tag ``json:"discount"``: Discount holds early-payment discount settings.
- `Fine` (`*PaymentFine`) — tag ``json:"fine"``: Fine holds late-payment fine settings.
- `Interest` (`*PaymentInterest`) — tag ``json:"interest"``: Interest holds late-payment monthly interest settings.
- `PostalService` (`bool`) — tag ``json:"postalService"``: PostalService reports whether the bank slip is mailed via Correios.
- `ThreeDSecureChallengeURL` (`string`) — tag ``json:"threeDSecureChallengeUrl"``: ThreeDSecureChallengeURL is the 3DS2 challenge URL when required.

#### `type LeanPaymentsService` (struct)

```go
type LeanPaymentsService struct {
	// client is the parent [Client] used to execute HTTP requests.
	client *Client
}
```

LeanPaymentsService provides operations on summarized payment resources
(/v3/lean/payments). It is safe for concurrent use.

**Métodos:**

```go
func (s *LeanPaymentsService) All(ctx context.Context, opts PaymentListOptions) iter.Seq2[LeanPayment, error]
```

- **Parâmetros:** `ctx context.Context`, `opts PaymentListOptions`
- **Retornos:** `iter.Seq2[LeanPayment, error]`

All returns a lazy [iter.Seq2] iterator over all [LeanPayment] resources
matching opts.

```go
func (s *LeanPaymentsService) CaptureAuthorized(ctx context.Context, id string) (LeanPayment, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `LeanPayment`, `*Response`, `error`

CaptureAuthorized captures a pre-authorized charge returning a [LeanPayment]
(POST /v3/lean/payments/{id}/captureAuthorizedPayment). It is never retried
automatically.

```go
func (s *LeanPaymentsService) Create(ctx context.Context, in PaymentCreate) (LeanPayment, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in PaymentCreate`
- **Retornos:** `LeanPayment`, `*Response`, `error`

Create creates a new charge returning a [LeanPayment]
(POST /v3/lean/payments). Create is never retried automatically.

```go
func (s *LeanPaymentsService) CreateWithCreditCard(ctx context.Context, in PaymentCreateWithCreditCard) (LeanPayment, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in PaymentCreateWithCreditCard`
- **Retornos:** `LeanPayment`, `*Response`, `error`

CreateWithCreditCard creates a credit card charge returning a [LeanPayment]
(POST /v3/lean/payments/). It is never retried automatically.

```go
func (s *LeanPaymentsService) Delete(ctx context.Context, id string) (PaymentDeleteResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `PaymentDeleteResult`, `*Response`, `error`

Delete removes an existing charge (DELETE /v3/lean/payments/{id}). It is
never retried automatically.

```go
func (s *LeanPaymentsService) Get(ctx context.Context, id string) (LeanPayment, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `LeanPayment`, `*Response`, `error`

Get retrieves a single [LeanPayment] by id (GET /v3/lean/payments/{id}).

```go
func (s *LeanPaymentsService) List(ctx context.Context, opts PaymentListOptions) (Page[LeanPayment], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts PaymentListOptions`
- **Retornos:** `Page[LeanPayment]`, `*Response`, `error`

List retrieves a [Page] of [LeanPayment] resources matching opts
(GET /v3/lean/payments).

```go
func (s *LeanPaymentsService) ReceiveInCash(ctx context.Context, id string, in PaymentReceiveInCash) (LeanPayment, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `in PaymentReceiveInCash`
- **Retornos:** `LeanPayment`, `*Response`, `error`

ReceiveInCash marks a charge as received in cash returning a [LeanPayment]
(POST /v3/lean/payments/{id}/receiveInCash). It is never retried
automatically.

```go
func (s *LeanPaymentsService) Refund(ctx context.Context, id string, in PaymentRefundRequest) (LeanPayment, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `in PaymentRefundRequest`
- **Retornos:** `LeanPayment`, `*Response`, `error`

Refund refunds a charge returning a [LeanPayment]
(POST /v3/lean/payments/{id}/refund). It is never retried automatically.

```go
func (s *LeanPaymentsService) Restore(ctx context.Context, id string) (LeanPayment, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `LeanPayment`, `*Response`, `error`

Restore restores a removed charge returning a [LeanPayment]
(POST /v3/lean/payments/{id}/restore). It is never retried automatically.

```go
func (s *LeanPaymentsService) UndoReceivedInCash(ctx context.Context, id string) (LeanPayment, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `LeanPayment`, `*Response`, `error`

UndoReceivedInCash reverts a cash-receipt confirmation returning a
[LeanPayment] (POST /v3/lean/payments/{id}/undoReceivedInCash). It is never
retried automatically.

```go
func (s *LeanPaymentsService) Update(ctx context.Context, id string, in PaymentUpdate) (LeanPayment, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `in PaymentUpdate`
- **Retornos:** `LeanPayment`, `*Response`, `error`

Update modifies an existing charge returning a [LeanPayment]
(PUT /v3/lean/payments/{id}). It is never retried automatically.

#### `type ListOptions` (struct)

```go
type ListOptions struct {
	// Limit is the maximum number of items requested per page (1 to 100). Zero
	// uses the Asaas default (10) and is omitted from the query string.
	Limit int
	// Offset is the zero-based index of the first item to return.
	Offset int
	// MaxPages caps the number of pages fetched by an All iterator before
	// returning [ErrTooManyPages]. Zero uses [DefaultMaxPages].
	MaxPages int
}
```

ListOptions configures offset/limit pagination for Asaas list endpoints.

**Campos:**

- `Limit` (`int`): Limit is the maximum number of items requested per page (1 to 100). Zero
- `Offset` (`int`): Offset is the zero-based index of the first item to return.
- `MaxPages` (`int`): MaxPages caps the number of pages fetched by an All iterator before

#### `type MobilePhoneRecharge` (struct)

```go
type MobilePhoneRecharge struct {
	// ID is the unique recharge identifier.
	ID string `json:"id"`
	// Value is the recharge amount in BRL.
	Value Money `json:"value"`
	// PhoneNumber is the recharged mobile number.
	PhoneNumber string `json:"phoneNumber"`
	// Status is the recharge status.
	Status string `json:"status"`
	// CanBeCancelled reports whether the recharge can be canceled.
	CanBeCancelled bool `json:"canBeCancelled"`
	// OperatorName is the carrier name.
	OperatorName string `json:"operatorName"`
}
```

MobilePhoneRecharge represents a mobile phone top-up
(/v3/mobilePhoneRecharges).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the unique recharge identifier.
- `Value` (`Money`) — tag ``json:"value"``: Value is the recharge amount in BRL.
- `PhoneNumber` (`string`) — tag ``json:"phoneNumber"``: PhoneNumber is the recharged mobile number.
- `Status` (`string`) — tag ``json:"status"``: Status is the recharge status.
- `CanBeCancelled` (`bool`) — tag ``json:"canBeCancelled"``: CanBeCancelled reports whether the recharge can be canceled.
- `OperatorName` (`string`) — tag ``json:"operatorName"``: OperatorName is the carrier name.

#### `type MobilePhoneRechargeCreate` (struct)

```go
type MobilePhoneRechargeCreate struct {
	// Value is the recharge amount in BRL (required).
	Value Money `json:"value"`
	// PhoneNumber is the target phone number with DDD (required).
	PhoneNumber string `json:"phoneNumber"`
}
```

MobilePhoneRechargeCreate holds parameters for requesting a mobile phone
recharge (POST /v3/mobilePhoneRecharges).

**Campos:**

- `Value` (`Money`) — tag ``json:"value"``: Value is the recharge amount in BRL (required).
- `PhoneNumber` (`string`) — tag ``json:"phoneNumber"``: PhoneNumber is the target phone number with DDD (required).

#### `type MobilePhoneRechargeProvider` (struct)

```go
type MobilePhoneRechargeProvider struct {
	// Name is the mobile carrier name.
	Name string `json:"name"`
	// Values lists available recharge plans and amounts.
	Values []MobilePhoneRechargeProviderValue `json:"values"`
}
```

MobilePhoneRechargeProvider holds the carrier name and available recharge
amounts returned by GET /v3/mobilePhoneRecharges/{phoneNumber}/provider.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the mobile carrier name.
- `Values` (`[]MobilePhoneRechargeProviderValue`) — tag ``json:"values"``: Values lists available recharge plans and amounts.

#### `type MobilePhoneRechargeProviderValue` (struct)

```go
type MobilePhoneRechargeProviderValue struct {
	// Name is the recharge plan name.
	Name string `json:"name"`
	// Description is the recharge plan description.
	Description string `json:"description"`
	// Bonus describes any carrier bonus.
	Bonus string `json:"bonus"`
	// MinValue is the minimum allowed amount in BRL.
	MinValue *Money `json:"minValue"`
	// MaxValue is the maximum allowed amount in BRL.
	MaxValue *Money `json:"maxValue"`
}
```

MobilePhoneRechargeProviderValue describes one available recharge option for
a carrier.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the recharge plan name.
- `Description` (`string`) — tag ``json:"description"``: Description is the recharge plan description.
- `Bonus` (`string`) — tag ``json:"bonus"``: Bonus describes any carrier bonus.
- `MinValue` (`*Money`) — tag ``json:"minValue"``: MinValue is the minimum allowed amount in BRL.
- `MaxValue` (`*Money`) — tag ``json:"maxValue"``: MaxValue is the maximum allowed amount in BRL.

#### `type MobileRechargesService` (struct)

```go
type MobileRechargesService struct {
	// client is the parent [Client] used to execute HTTP requests.
	client *Client
}
```

MobileRechargesService provides mobile phone recharge operations
(/v3/mobilePhoneRecharges). It is safe for concurrent use.

**Métodos:**

```go
func (s *MobileRechargesService) All(ctx context.Context, opts ListOptions) iter.Seq2[MobilePhoneRecharge, error]
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `iter.Seq2[MobilePhoneRecharge, error]`

All returns a lazy [iter.Seq2] iterator over all [MobilePhoneRecharge]
resources.

```go
func (s *MobileRechargesService) Cancel(ctx context.Context, id string) (MobilePhoneRecharge, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `MobilePhoneRecharge`, `*Response`, `error`

Cancel cancels a pending mobile phone recharge
(POST /v3/mobilePhoneRecharges/{id}/cancel). It is never retried
automatically.

```go
func (s *MobileRechargesService) Create(ctx context.Context, in MobilePhoneRechargeCreate) (MobilePhoneRecharge, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in MobilePhoneRechargeCreate`
- **Retornos:** `MobilePhoneRecharge`, `*Response`, `error`

Create requests a mobile phone recharge (POST /v3/mobilePhoneRecharges).
Because this operation moves money, it is never retried automatically on 5xx
or dropped connections.

```go
func (s *MobileRechargesService) FindProvider(ctx context.Context, phoneNumber string) (MobilePhoneRechargeProvider, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `phoneNumber string`
- **Retornos:** `MobilePhoneRechargeProvider`, `*Response`, `error`

FindProvider discovers the carrier and available values for phoneNumber
(GET /v3/mobilePhoneRecharges/{phoneNumber}/provider).

```go
func (s *MobileRechargesService) Get(ctx context.Context, id string) (MobilePhoneRecharge, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `MobilePhoneRecharge`, `*Response`, `error`

Get retrieves a single [MobilePhoneRecharge] by id
(GET /v3/mobilePhoneRecharges/{id}).

```go
func (s *MobileRechargesService) List(ctx context.Context, opts ListOptions) (Page[MobilePhoneRecharge], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `Page[MobilePhoneRecharge]`, `*Response`, `error`

List retrieves a [Page] of [MobilePhoneRecharge] resources
(GET /v3/mobilePhoneRecharges).

#### `type Money` (struct)

```go
type Money struct {
	// minor is the amount in the currency's minor unit (cents for BRL).
	minor int64
	// currency identifies the currency of minor.
	currency Currency
}
```

Money is an exact monetary value stored as an integer count of the
currency's minor unit (centavos for [BRL]), never as a float. The zero value
has no currency and is not usable until built with [NewMoney] or
[ParseMoney], or decoded from JSON (which defaults to [DefaultCurrency]).

**Construtores:**

```go
func NewMoney(minor int64, currency Currency) (Money, error)
```

- **Parâmetros:** `minor int64`, `currency Currency`
- **Retornos:** `Money`, `error`

NewMoney returns a [Money] worth minor minor units of currency.

```go
func ParseMoney(text string, currency Currency) (Money, error)
```

- **Parâmetros:** `text string`, `currency Currency`
- **Retornos:** `Money`, `error`

ParseMoney parses an exact decimal amount for currency without using floats.
It accepts an optional sign, digits with an optional fraction, and an
optional decimal exponent (for example "0.1", "1e2", "-0.01", "129.90").
Extra trailing zeros beyond the currency's places are accepted only when
they carry no value; any other extra place returns [ErrTooManyDecimals]
instead of rounding.

**Métodos:**

```go
func (m Money) Add(other Money) (Money, error)
```

- **Parâmetros:** `other Money`
- **Retornos:** `Money`, `error`

Add returns m + other, requiring the same currency and checking overflow.

```go
func (m Money) Compare(other Money) (int, error)
```

- **Parâmetros:** `other Money`
- **Retornos:** `int`, `error`

Compare returns -1, 0, or 1 as m is less than, equal to, or greater than
other. Different currencies return [ErrCurrencyMismatch].

```go
func (m Money) Currency() Currency
```

- **Retornos:** `Currency`

Currency returns the currency of m.

```go
func (m Money) IsZero() bool
```

- **Retornos:** `bool`

IsZero reports whether m is exactly zero. Check [Money.Currency] to
distinguish an initialized zero amount from an uninitialized zero value.

```go
func (m Money) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes m as a JSON decimal number, such as 129.90, without
passing through a float. The zero value encodes as null.

```go
func (m Money) MarshalText() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalText encodes m as its stable decimal text, for query and form values.

```go
func (m Money) Minor() int64
```

- **Retornos:** `int64`

Minor returns the amount in the currency's minor unit.

```go
func (m Money) MoneyText() MoneyText
```

- **Retornos:** `MoneyText`

MoneyText returns m wrapped as a [MoneyText] for JSON string encoding.

```go
func (m Money) Neg() (Money, error)
```

- **Retornos:** `Money`, `error`

Neg returns -m, or [ErrOverflow] when m is [math.MinInt64] minor units
(whose positive value does not fit in int64).

```go
func (m Money) Split(n int) ([]Money, error)
```

- **Parâmetros:** `n int`
- **Retornos:** `[]Money`, `error`

Split divides m into n parts whose sum is exactly m, distributing the
remainder one minor unit at a time to the first parts. For example,
BRL 100.00 split in 3 returns 33.34, 33.33, and 33.33, losing no cent.
Negative amounts mirror the distribution with negative parts.

```go
func (m Money) String() string
```

- **Retornos:** `string`

String returns the stable decimal text for m, such as "129.90" or "-0.01".
It uses a dot, no grouping, and exactly the currency's decimal places, with
no regional formatting. The zero value returns "".

```go
func (m Money) Sub(other Money) (Money, error)
```

- **Parâmetros:** `other Money`
- **Retornos:** `Money`, `error`

Sub returns m - other, requiring the same currency and checking overflow.

```go
func (m *Money) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a JSON decimal number (such as 129.90 or 1e2) or a
JSON string (such as "129.90") into m, without passing through a float.
Precedence for the currency is: an object {"amount":129.90,"currency":"BRL"}
always wins, then a currency already set on m, then [DefaultCurrency].
Following standard encoding/json convention, JSON null is a no-op: it leaves
m unchanged and returns nil. On a fresh value field, null leaves the empty
zero value (Currency() == "") without inventing a currency, keeping it
distinct from an explicit zero amount (such as 0.00 BRL). Use *Money when
pointer-level optionality is preferred.

```go
func (m *Money) UnmarshalText(text []byte) error
```

- **Parâmetros:** `text []byte`
- **Retornos:** `error`

UnmarshalText decodes text produced by [Money.MarshalText] into m, using
the currency already set on m or falling back to [DefaultCurrency].

#### `type MoneyText` (named)

```go
type MoneyText Money
```

MoneyText is a [Money] that encodes in JSON as a string, such as "129.90",
for endpoints that quote amounts. Use [Money] (a JSON number) for standard
Asaas monetary fields.

**Métodos:**

```go
func (t MoneyText) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes t as a JSON string, such as "129.90".

```go
func (t MoneyText) MarshalText() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalText encodes t as its stable decimal text.

```go
func (t MoneyText) Money() Money
```

- **Retornos:** `Money`

Money returns t as a [Money].

```go
func (t MoneyText) String() string
```

- **Retornos:** `string`

String returns the stable decimal text for t.

```go
func (t *MoneyText) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a JSON string or number into t, using the currency
already set on t, [DefaultCurrency], or the object form like
[Money.UnmarshalJSON].

```go
func (t *MoneyText) UnmarshalText(text []byte) error
```

- **Parâmetros:** `text []byte`
- **Retornos:** `error`

UnmarshalText decodes decimal text into t, using the currency already set on
t or falling back to [DefaultCurrency].

#### `type MyAccountDisableResult` (struct)

```go
type MyAccountDisableResult struct {
	// Observations explains the closure status.
	Observations string `json:"observations"`
}
```

MyAccountDisableResult holds confirmation returned by DELETE /v3/myAccount/.

**Campos:**

- `Observations` (`string`) — tag ``json:"observations"``: Observations explains the closure status.

#### `type MyAccountService` (struct)

```go
type MyAccountService struct {
	// client is the parent [Client] used to execute HTTP requests.
	client *Client
}
```

MyAccountService provides authenticated account profile, fees, checkout
branding, wallets, BC Protege+, and White Label onboarding document
operations (/v3/myAccount and /v3/wallets). It is safe for concurrent use.

**Métodos:**

```go
func (s *MyAccountService) Delete(ctx context.Context, removeReason string) (MyAccountDisableResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `removeReason string`
- **Retornos:** `MyAccountDisableResult`, `*Response`, `error`

Delete closes the authenticated White Label subaccount
(DELETE /v3/myAccount/). It is never retried automatically.

```go
func (s *MyAccountService) DeleteDocumentFile(ctx context.Context, id string) (AccountDocumentDeleteResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `AccountDocumentDeleteResult`, `*Response`, `error`

DeleteDocumentFile removes a submitted onboarding document file
(DELETE /v3/myAccount/documents/files/{id}). It is never retried
automatically.

```go
func (s *MyAccountService) GetAccountNumber(ctx context.Context) (AccountNumber, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `AccountNumber`, `*Response`, `error`

GetAccountNumber retrieves the Asaas agency and account numbers
(GET /v3/myAccount/accountNumber).

```go
func (s *MyAccountService) GetAccountOpeningPermission(ctx context.Context) (AccountOpeningPermission, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `AccountOpeningPermission`, `*Response`, `error`

GetAccountOpeningPermission checks the BC Protege+ status
(GET /v3/myAccount/accountOpeningPermission/).

```go
func (s *MyAccountService) GetCommercialInfo(ctx context.Context) (CommercialInfo, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `CommercialInfo`, `*Response`, `error`

GetCommercialInfo retrieves commercial profile data
(GET /v3/myAccount/commercialInfo/).

```go
func (s *MyAccountService) GetDocumentFile(ctx context.Context, id string) (AccountDocumentFile, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `AccountDocumentFile`, `*Response`, `error`

GetDocumentFile retrieves a submitted onboarding document file
(GET /v3/myAccount/documents/files/{id}).

```go
func (s *MyAccountService) GetFees(ctx context.Context) (AccountFees, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `AccountFees`, `*Response`, `error`

GetFees retrieves the account's fee schedule (GET /v3/myAccount/fees/).

```go
func (s *MyAccountService) GetPaymentCheckoutConfig(ctx context.Context) (PaymentCheckoutConfig, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `PaymentCheckoutConfig`, `*Response`, `error`

GetPaymentCheckoutConfig retrieves invoice customization settings
(GET /v3/myAccount/paymentCheckoutConfig/).

```go
func (s *MyAccountService) GetStatus(ctx context.Context) (MyAccountStatus, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `MyAccountStatus`, `*Response`, `error`

GetStatus retrieves the account's onboarding approval status
(GET /v3/myAccount/status/).

```go
func (s *MyAccountService) ListDocuments(ctx context.Context) (AccountDocumentList, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `AccountDocumentList`, `*Response`, `error`

ListDocuments retrieves pending onboarding documents
(GET /v3/myAccount/documents).

```go
func (s *MyAccountService) ListWallets(ctx context.Context) (Page[Wallet], *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `Page[Wallet]`, `*Response`, `error`

ListWallets retrieves the wallets belonging to the account
(GET /v3/wallets/).

```go
func (s *MyAccountService) QueryAccountOpeningPermission(ctx context.Context) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `*Response`, `error`

QueryAccountOpeningPermission requests a new BC Protege+ query
(POST /v3/myAccount/accountOpeningPermission/query). It is never retried
automatically.

```go
func (s *MyAccountService) SavePaymentCheckoutConfig(ctx context.Context, in PaymentCheckoutConfigSave) (PaymentCheckoutConfig, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in PaymentCheckoutConfigSave`
- **Retornos:** `PaymentCheckoutConfig`, `*Response`, `error`

SavePaymentCheckoutConfig saves invoice customization settings as
multipart/form-data (POST /v3/myAccount/paymentCheckoutConfig/). It is never
retried automatically.

```go
func (s *MyAccountService) UpdateCommercialInfo(ctx context.Context, in CommercialInfoUpdate) (CommercialInfo, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CommercialInfoUpdate`
- **Retornos:** `CommercialInfo`, `*Response`, `error`

UpdateCommercialInfo updates commercial profile data
(POST /v3/myAccount/commercialInfo/). It is never retried automatically.

```go
func (s *MyAccountService) UpdateDocumentFile(ctx context.Context, id string, file UploadFile) (AccountDocumentFile, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `file UploadFile`
- **Retornos:** `AccountDocumentFile`, `*Response`, `error`

UpdateDocumentFile replaces a submitted onboarding document file
(POST /v3/myAccount/documents/files/{id}). It is never retried automatically.

```go
func (s *MyAccountService) UploadDocument(ctx context.Context, id string, in AccountDocumentUpload) (AccountDocumentFile, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `in AccountDocumentUpload`
- **Retornos:** `AccountDocumentFile`, `*Response`, `error`

UploadDocument uploads an onboarding document for document group id
(POST /v3/myAccount/documents/{id}). It is never retried automatically.

#### `type MyAccountStatus` (struct)

```go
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
```

MyAccountStatus holds onboarding approval status for the account
(GET /v3/myAccount/status/).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the account identifier.
- `CommercialInfo` (`string`) — tag ``json:"commercialInfo"``: CommercialInfo is the commercial info approval status.
- `BankAccountInfo` (`string`) — tag ``json:"bankAccountInfo"``: BankAccountInfo is the bank account approval status.
- `Documentation` (`string`) — tag ``json:"documentation"``: Documentation is the documents approval status.
- `General` (`string`) — tag ``json:"general"``: General is the overall account approval status.
- `BacenAccountOpeningPermission` (`string`) — tag ``json:"bacenAccountOpeningPermission"``: BacenAccountOpeningPermission is the BC Protege+ status.

#### `type NotificationBatchItem` (struct)

```go
type NotificationBatchItem struct {
	// ID is the notification rule identifier (required).
	ID string `json:"id"`
	// Enabled toggles the notification rule.
	Enabled *bool `json:"enabled,omitempty"`
	// EmailEnabledForProvider toggles provider email alerts.
	EmailEnabledForProvider *bool `json:"emailEnabledForProvider,omitempty"`
	// SMSEnabledForProvider toggles provider SMS alerts.
	SMSEnabledForProvider *bool `json:"smsEnabledForProvider,omitempty"`
	// EmailEnabledForCustomer toggles customer email alerts.
	EmailEnabledForCustomer *bool `json:"emailEnabledForCustomer,omitempty"`
	// SMSEnabledForCustomer toggles customer SMS alerts.
	SMSEnabledForCustomer *bool `json:"smsEnabledForCustomer,omitempty"`
	// PhoneCallEnabledForCustomer toggles customer phone call alerts.
	PhoneCallEnabledForCustomer *bool `json:"phoneCallEnabledForCustomer,omitempty"`
	// WhatsAppEnabledForCustomer toggles customer WhatsApp alerts.
	WhatsAppEnabledForCustomer *bool `json:"whatsappEnabledForCustomer,omitempty"`
	// ScheduleOffset sets the days offset relative to due date.
	ScheduleOffset *int `json:"scheduleOffset,omitempty"`
}
```

NotificationBatchItem describes a single notification rule inside
[NotificationBatchUpdate].

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the notification rule identifier (required).
- `Enabled` (`*bool`) — tag ``json:"enabled,omitempty"``: Enabled toggles the notification rule.
- `EmailEnabledForProvider` (`*bool`) — tag ``json:"emailEnabledForProvider,omitempty"``: EmailEnabledForProvider toggles provider email alerts.
- `SMSEnabledForProvider` (`*bool`) — tag ``json:"smsEnabledForProvider,omitempty"``: SMSEnabledForProvider toggles provider SMS alerts.
- `EmailEnabledForCustomer` (`*bool`) — tag ``json:"emailEnabledForCustomer,omitempty"``: EmailEnabledForCustomer toggles customer email alerts.
- `SMSEnabledForCustomer` (`*bool`) — tag ``json:"smsEnabledForCustomer,omitempty"``: SMSEnabledForCustomer toggles customer SMS alerts.
- `PhoneCallEnabledForCustomer` (`*bool`) — tag ``json:"phoneCallEnabledForCustomer,omitempty"``: PhoneCallEnabledForCustomer toggles customer phone call alerts.
- `WhatsAppEnabledForCustomer` (`*bool`) — tag ``json:"whatsappEnabledForCustomer,omitempty"``: WhatsAppEnabledForCustomer toggles customer WhatsApp alerts.
- `ScheduleOffset` (`*int`) — tag ``json:"scheduleOffset,omitempty"``: ScheduleOffset sets the days offset relative to due date.

#### `type NotificationBatchResult` (struct)

```go
type NotificationBatchResult struct {
	// Notifications is the list of updated notification rules.
	Notifications []CustomerNotification `json:"notifications"`
}
```

NotificationBatchResult holds the updated notification rules returned by
PUT /v3/notifications/batch.

**Campos:**

- `Notifications` (`[]CustomerNotification`) — tag ``json:"notifications"``: Notifications is the list of updated notification rules.

#### `type NotificationBatchUpdate` (struct)

```go
type NotificationBatchUpdate struct {
	// Customer is the owning customer identifier (required).
	Customer string `json:"customer"`
	// Notifications lists the notification updates to apply.
	Notifications []NotificationBatchItem `json:"notifications"`
}
```

NotificationBatchUpdate holds parameters for updating multiple notification
rules for a customer in one call (PUT /v3/notifications/batch).

**Campos:**

- `Customer` (`string`) — tag ``json:"customer"``: Customer is the owning customer identifier (required).
- `Notifications` (`[]NotificationBatchItem`) — tag ``json:"notifications"``: Notifications lists the notification updates to apply.

#### `type NotificationEvent` (named)

```go
type NotificationEvent string
```

NotificationEvent identifies the billing event that triggers a customer
notification. It is a typed string so new values returned by the API decode
without error.

#### `type NotificationUpdate` (struct)

```go
type NotificationUpdate struct {
	// Enabled toggles the notification rule.
	Enabled *bool `json:"enabled,omitempty"`
	// EmailEnabledForProvider toggles provider email alerts.
	EmailEnabledForProvider *bool `json:"emailEnabledForProvider,omitempty"`
	// SMSEnabledForProvider toggles provider SMS alerts.
	SMSEnabledForProvider *bool `json:"smsEnabledForProvider,omitempty"`
	// EmailEnabledForCustomer toggles customer email alerts.
	EmailEnabledForCustomer *bool `json:"emailEnabledForCustomer,omitempty"`
	// SMSEnabledForCustomer toggles customer SMS alerts.
	SMSEnabledForCustomer *bool `json:"smsEnabledForCustomer,omitempty"`
	// PhoneCallEnabledForCustomer toggles customer phone call alerts.
	PhoneCallEnabledForCustomer *bool `json:"phoneCallEnabledForCustomer,omitempty"`
	// WhatsAppEnabledForCustomer toggles customer WhatsApp alerts.
	WhatsAppEnabledForCustomer *bool `json:"whatsappEnabledForCustomer,omitempty"`
	// ScheduleOffset sets the days offset relative to due date.
	ScheduleOffset *int `json:"scheduleOffset,omitempty"`
}
```

NotificationUpdate holds fields to modify on a single customer notification
rule (PUT /v3/notifications/{id}).

**Campos:**

- `Enabled` (`*bool`) — tag ``json:"enabled,omitempty"``: Enabled toggles the notification rule.
- `EmailEnabledForProvider` (`*bool`) — tag ``json:"emailEnabledForProvider,omitempty"``: EmailEnabledForProvider toggles provider email alerts.
- `SMSEnabledForProvider` (`*bool`) — tag ``json:"smsEnabledForProvider,omitempty"``: SMSEnabledForProvider toggles provider SMS alerts.
- `EmailEnabledForCustomer` (`*bool`) — tag ``json:"emailEnabledForCustomer,omitempty"``: EmailEnabledForCustomer toggles customer email alerts.
- `SMSEnabledForCustomer` (`*bool`) — tag ``json:"smsEnabledForCustomer,omitempty"``: SMSEnabledForCustomer toggles customer SMS alerts.
- `PhoneCallEnabledForCustomer` (`*bool`) — tag ``json:"phoneCallEnabledForCustomer,omitempty"``: PhoneCallEnabledForCustomer toggles customer phone call alerts.
- `WhatsAppEnabledForCustomer` (`*bool`) — tag ``json:"whatsappEnabledForCustomer,omitempty"``: WhatsAppEnabledForCustomer toggles customer WhatsApp alerts.
- `ScheduleOffset` (`*int`) — tag ``json:"scheduleOffset,omitempty"``: ScheduleOffset sets the days offset relative to due date.

#### `type NotificationsService` (struct)

```go
type NotificationsService struct {
	// client is the parent [Client] used to execute HTTP requests.
	client *Client
}
```

NotificationsService provides operations for updating customer notification
rules (/v3/notifications). It is safe for concurrent use.

**Métodos:**

```go
func (s *NotificationsService) Update(ctx context.Context, id string, in NotificationUpdate) (CustomerNotification, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `in NotificationUpdate`
- **Retornos:** `CustomerNotification`, `*Response`, `error`

Update modifies a single customer notification rule
(PUT /v3/notifications/{id}). It is never retried automatically.

```go
func (s *NotificationsService) UpdateBatch(ctx context.Context, in NotificationBatchUpdate) (NotificationBatchResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in NotificationBatchUpdate`
- **Retornos:** `NotificationBatchResult`, `*Response`, `error`

UpdateBatch modifies multiple notification rules for a customer
(PUT /v3/notifications/batch). It is never retried automatically.

#### `type Option` (named)

```go
type Option func(*config) error
```

Option configures a [Client] created by [NewClient] or [NewClientFromEnv].

**Construtores:**

```go
func WithApplicationName(name string) Option
```

- **Parâmetros:** `name string`
- **Retornos:** `Option`

WithApplicationName sets the User-Agent header to
"<name> asaas-go/<Version>", identifying the caller's application as required
by Asaas while preserving the SDK identifier.

```go
func WithAuth(auth Authenticator) Option
```

- **Parâmetros:** `auth Authenticator`
- **Retornos:** `Option`

WithAuth sets the [Authenticator] applied to every outgoing request attempt.

```go
func WithBaseURL(rawURL string) Option
```

- **Parâmetros:** `rawURL string`
- **Retornos:** `Option`

WithBaseURL overrides the API base URL. Only HTTPS URLs are accepted, except
for loopback addresses (localhost, 127.0.0.0/8, ::1), where HTTP is allowed.
Userinfo, query strings, and fragments are rejected.

```go
func WithEnvironment(env Environment) Option
```

- **Parâmetros:** `env Environment`
- **Retornos:** `Option`

WithEnvironment selects the target Asaas API [Environment] ([Production] or
[Sandbox]). [Production] is the default. An explicit [WithBaseURL] always
takes precedence over [WithEnvironment], regardless of option order.

```go
func WithHTTPClient(hc *http.Client) Option
```

- **Parâmetros:** `hc *http.Client`
- **Retornos:** `Option`

WithHTTPClient sets the [*http.Client] used as the base for API requests.
[NewClient] copies the struct so the caller's [*http.Client] is never mutated.
The copy keeps Transport and Jar, but its Timeout and CheckRedirect are
replaced: use [WithTimeout] to change the time limit.

```go
func WithHeader(name, value string) Option
```

- **Parâmetros:** `name string`, `value string`
- **Retornos:** `Option`

WithHeader adds a default header sent on every outgoing request. It rejects
invalid header names or values as well as access_token, Authorization, Host,
and Content-Length.

```go
func WithLogger(logger *slog.Logger) Option
```

- **Parâmetros:** `logger *slog.Logger`
- **Retornos:** `Option`

WithLogger configures an [*slog.Logger] that receives Debug-level request
summaries without headers, bodies, or query strings.

```go
func WithMaxConcurrentGETs(limit int) Option
```

- **Parâmetros:** `limit int`
- **Retornos:** `Option`

WithMaxConcurrentGETs limits how many GET requests this [Client] may keep in
flight simultaneously. Asaas enforces a ceiling of 50 concurrent GET requests
per account ([DefaultMaxConcurrentGETs]). Pass a positive limit to enable
client-side throttling; when not set, no client-side concurrency cap is
applied.

```go
func WithMaxResponseBytes(n int64) Option
```

- **Parâmetros:** `n int64`
- **Retornos:** `Option`

WithMaxResponseBytes sets the maximum number of bytes read from an HTTP
response body before returning [ErrResponseTooLarge].

```go
func WithRetry(policy RetryPolicy) Option
```

- **Parâmetros:** `policy RetryPolicy`
- **Retornos:** `Option`

WithRetry configures the [RetryPolicy] used for transient failures on safe
read-only requests (GET, HEAD, OPTIONS). Non-idempotent requests (POST, PUT,
PATCH, DELETE) are never retried automatically.

```go
func WithTimeout(d time.Duration) Option
```

- **Parâmetros:** `d time.Duration`
- **Retornos:** `Option`

WithTimeout sets the per-attempt timeout covering request transmission and
response body reading.

```go
func WithUserAgent(ua string) Option
```

- **Parâmetros:** `ua string`
- **Retornos:** `Option`

WithUserAgent overrides the default User-Agent header ("asaas-go/<Version>").
The Asaas API requires a User-Agent header on all accounts created since
2024-06-13.

#### `type Page` (struct)

```go
type Page[T any] struct {
	// Object is the Asaas envelope type (typically "list").
	Object string `json:"object"`
	// HasMore reports whether more items are available after this page.
	HasMore bool `json:"hasMore"`
	// TotalCount is the total number of items matching the query.
	TotalCount int `json:"totalCount"`
	// Limit is the page size applied by the server.
	Limit int `json:"limit"`
	// Offset is the zero-based starting position of this page.
	Offset int `json:"offset"`
	// Data holds the items returned in this page.
	Data []T `json:"data"`
}
```

Page holds a single offset-paginated response from the Asaas API.

**Campos:**

- `Object` (`string`) — tag ``json:"object"``: Object is the Asaas envelope type (typically "list").
- `HasMore` (`bool`) — tag ``json:"hasMore"``: HasMore reports whether more items are available after this page.
- `TotalCount` (`int`) — tag ``json:"totalCount"``: TotalCount is the total number of items matching the query.
- `Limit` (`int`) — tag ``json:"limit"``: Limit is the page size applied by the server.
- `Offset` (`int`) — tag ``json:"offset"``: Offset is the zero-based starting position of this page.
- `Data` (`[]T`) — tag ``json:"data"``: Data holds the items returned in this page.

#### `type Payment` (struct)

```go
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
```

Payment represents an Asaas charge resource returned by the API.

**Campos:**

- `Object` (`string`) — tag ``json:"object"``: Object is the Asaas resource type ("payment").
- `ID` (`string`) — tag ``json:"id"``: ID is the unique Asaas payment identifier (e.g. "pay_080225913252").
- `DateCreated` (`Date`) — tag ``json:"dateCreated"``: DateCreated is the calendar date when the charge was created (YYYY-MM-DD).
- `Customer` (`string`) — tag ``json:"customer"``: Customer is the unique identifier of the billed customer.
- `Subscription` (`string`) — tag ``json:"subscription"``: Subscription is the owning subscription identifier, if any.
- `Installment` (`string`) — tag ``json:"installment"``: Installment is the owning installment identifier, if any.
- `CheckoutSession` (`string`) — tag ``json:"checkoutSession"``: CheckoutSession is the associated checkout session identifier, if any.
- `PaymentLink` (`string`) — tag ``json:"paymentLink"``: PaymentLink is the originating payment link identifier, if any.
- `Value` (`Money`) — tag ``json:"value"``: Value is the gross charge amount in BRL.
- `NetValue` (`*Money`) — tag ``json:"netValue"``: NetValue is the net amount credited after Asaas fees, in BRL.
- `OriginalValue` (`*Money`) — tag ``json:"originalValue"``: OriginalValue is the original charge amount before adjustments, in BRL.
- `InterestValue` (`*Money`) — tag ``json:"interestValue"``: InterestValue is the interest and fine amount accrued, in BRL.
- `Description` (`string`) — tag ``json:"description"``: Description is the charge description shown to the customer.
- `BillingType` (`BillingType`) — tag ``json:"billingType"``: BillingType is the payment method for this charge.
- `CreditCard` (`*CreditCardInfo`) — tag ``json:"creditCard"``: CreditCard holds masked card details and token for card charges.
- `CanBePaidAfterDueDate` (`bool`) — tag ``json:"canBePaidAfterDueDate"``: CanBePaidAfterDueDate reports whether the boleto can be paid after due date.
- `PixTransaction` (`string`) — tag ``json:"pixTransaction"``: PixTransaction is the associated Pix transaction identifier, if any.
- `PixQrCodeID` (`string`) — tag ``json:"pixQrCodeId"``: PixQrCodeID is the associated static Pix QR code identifier, if any.
- `Status` (`PaymentStatus`) — tag ``json:"status"``: Status is the current payment lifecycle status.
- `DueDate` (`Date`) — tag ``json:"dueDate"``: DueDate is the current due date of the charge (YYYY-MM-DD).
- `OriginalDueDate` (`Date`) — tag ``json:"originalDueDate"``: OriginalDueDate is the original due date when the charge was created (YYYY-MM-DD).
- `PaymentDate` (`Date`) — tag ``json:"paymentDate"``: PaymentDate is the date the payment was confirmed by Asaas (YYYY-MM-DD).
- `ClientPaymentDate` (`Date`) — tag ``json:"clientPaymentDate"``: ClientPaymentDate is the date the customer actually paid (YYYY-MM-DD).
- `InstallmentNumber` (`*int`) — tag ``json:"installmentNumber"``: InstallmentNumber is the 1-based installment index when part of an installment.
- `InvoiceURL` (`string`) — tag ``json:"invoiceUrl"``: InvoiceURL is the hosted Asaas invoice URL.
- `InvoiceNumber` (`string`) — tag ``json:"invoiceNumber"``: InvoiceNumber is the sequential Asaas invoice number.
- `ExternalReference` (`string`) — tag ``json:"externalReference"``: ExternalReference is the caller's external identifier for the charge.
- `Deleted` (`bool`) — tag ``json:"deleted"``: Deleted reports whether the charge was soft-deleted.
- `Anticipated` (`bool`) — tag ``json:"anticipated"``: Anticipated reports whether the charge has been anticipated.
- `Anticipable` (`bool`) — tag ``json:"anticipable"``: Anticipable reports whether the charge is eligible for anticipation.
- `CreditDate` (`Date`) — tag ``json:"creditDate"``: CreditDate is the date funds were credited to the account (YYYY-MM-DD).
- `EstimatedCreditDate` (`Date`) — tag ``json:"estimatedCreditDate"``: EstimatedCreditDate is the estimated credit settlement date (YYYY-MM-DD).
- `TransactionReceiptURL` (`string`) — tag ``json:"transactionReceiptUrl"``: TransactionReceiptURL is the URL to the payment receipt, when available.
- `NossoNumero` (`string`) — tag ``json:"nossoNumero"``: NossoNumero is the bank slip identification number.
- `BankSlipURL` (`string`) — tag ``json:"bankSlipUrl"``: BankSlipURL is the URL to download the bank slip PDF.
- `Discount` (`*PaymentDiscount`) — tag ``json:"discount"``: Discount holds early-payment discount settings.
- `Fine` (`*PaymentFine`) — tag ``json:"fine"``: Fine holds late-payment fine settings.
- `Interest` (`*PaymentInterest`) — tag ``json:"interest"``: Interest holds late-payment monthly interest settings.
- `Split` (`[]PaymentSplit`) — tag ``json:"split"``: Split holds the payment split rules attached to this charge.
- `PostalService` (`bool`) — tag ``json:"postalService"``: PostalService reports whether the bank slip is mailed via Correios.
- `DaysAfterDueDateToRegistrationCancellation` (`*int`) — tag ``json:"daysAfterDueDateToRegistrationCancellation"``: DaysAfterDueDateToRegistrationCancellation is days after due date before boleto cancellation.
- `Chargeback` (`*PaymentChargeback`) — tag ``json:"chargeback"``: Chargeback holds chargeback details when a dispute exists.
- `Escrow` (`*PaymentEscrow`) — tag ``json:"escrow"``: Escrow holds escrow details when funds are held in escrow.
- `Refunds` (`[]PaymentRefund`) — tag ``json:"refunds"``: Refunds lists refunds performed on this charge.
- `ThreeDSecureChallengeURL` (`string`) — tag ``json:"threeDSecureChallengeUrl"``: ThreeDSecureChallengeURL is the 3DS2 challenge URL when required.

#### `type PaymentBankSlipRefundResult` (struct)

```go
type PaymentBankSlipRefundResult struct {
	// RequestURL is the URL where the customer can provide bank details for refund.
	RequestURL string `json:"requestUrl"`
}
```

PaymentBankSlipRefundResult holds the refund request URL returned by
POST /v3/payments/{id}/bankSlip/refund.

**Campos:**

- `RequestURL` (`string`) — tag ``json:"requestUrl"``: RequestURL is the URL where the customer can provide bank details for refund.

#### `type PaymentBillingInfo` (struct)

```go
type PaymentBillingInfo struct {
	// Pix holds Pix QR code details when applicable.
	Pix *PaymentPixQRCode `json:"pix"`
	// CreditCard holds masked credit card details when applicable.
	CreditCard *CreditCardInfo `json:"creditCard"`
	// BankSlip holds bank slip details when applicable.
	BankSlip *BankSlipBillingInfo `json:"bankSlip"`
}
```

PaymentBillingInfo holds payment method details returned by
GET /v3/payments/{id}/billingInfo.

**Campos:**

- `Pix` (`*PaymentPixQRCode`) — tag ``json:"pix"``: Pix holds Pix QR code details when applicable.
- `CreditCard` (`*CreditCardInfo`) — tag ``json:"creditCard"``: CreditCard holds masked credit card details when applicable.
- `BankSlip` (`*BankSlipBillingInfo`) — tag ``json:"bankSlip"``: BankSlip holds bank slip details when applicable.

#### `type PaymentCallback` (struct)

```go
type PaymentCallback struct {
	// SuccessURL is the URL the customer is redirected to after payment (required).
	SuccessURL string `json:"successUrl"`
	// AutoRedirect redirects the customer automatically when true.
	AutoRedirect *bool `json:"autoRedirect,omitempty"`
}
```

PaymentCallback configures the post-payment redirect URL for a charge.

**Campos:**

- `SuccessURL` (`string`) — tag ``json:"successUrl"``: SuccessURL is the URL the customer is redirected to after payment (required).
- `AutoRedirect` (`*bool`) — tag ``json:"autoRedirect,omitempty"``: AutoRedirect redirects the customer automatically when true.

#### `type PaymentCard` (struct)

```go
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
```

PaymentCard holds card details for POST /v3/payments/{id}/payWithCard.
Formatting and logging methods always redact all fields.

**Campos:**

- `HolderName` (`string`) — tag ``json:"holderName"``: HolderName is the cardholder name printed on the card.
- `Number` (`string`) — tag ``json:"number"``: Number is the full primary account number (PAN).
- `ExpiryMonth` (`string`) — tag ``json:"expiryMonth"``: ExpiryMonth is the two-digit expiration month.
- `ExpiryYear` (`string`) — tag ``json:"expiryYear"``: ExpiryYear is the four-digit expiration year.
- `CCV` (`string`) — tag ``json:"ccv"``: CCV is the card security code.
- `Holder` (`*PaymentCardHolder`) — tag ``json:"holder,omitempty"``: Holder holds optional detailed cardholder billing information.

**Métodos:**

```go
func (PaymentCard) Format(f fmt.State, _ rune)
```

- **Parâmetros:** `f fmt.State`, `_ rune`

Format redacts card details for all fmt verbs.

```go
func (PaymentCard) GoString() string
```

- **Retornos:** `string`

GoString redacts card details in %#v formatting.

```go
func (PaymentCard) LogValue() slog.Value
```

- **Retornos:** `slog.Value`

LogValue redacts card details in structured slog output.

```go
func (PaymentCard) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON redacts card details when serialized outside the SDK.

```go
func (PaymentCard) String() string
```

- **Retornos:** `string`

String redacts card details.

#### `type PaymentCardHolder` (struct)

```go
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
```

PaymentCardHolder holds cardholder details for POST /v3/payments/{id}/payWithCard.
Formatting and logging methods always redact all fields.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the cardholder full name (required).
- `Email` (`string`) — tag ``json:"email"``: Email is the cardholder email address (required).
- `CPFCNPJ` (`string`) — tag ``json:"cpfCnpj"``: CPFCNPJ is the cardholder CPF or CNPJ (required).
- `PostalCode` (`string`) — tag ``json:"postalCode"``: PostalCode is the cardholder postal code (required).
- `Address` (`*string`) — tag ``json:"address,omitempty"``: Address is the street name.
- `AddressNumber` (`*string`) — tag ``json:"addressNumber,omitempty"``: AddressNumber is the street number.
- `Complement` (`*string`) — tag ``json:"complement,omitempty"``: Complement is the address complement.
- `Province` (`*string`) — tag ``json:"province,omitempty"``: Province is the neighborhood or district.
- `City` (`*string`) — tag ``json:"city,omitempty"``: City is the city name.
- `UF` (`*string`) — tag ``json:"uf,omitempty"``: UF is the two-letter Brazilian state abbreviation.
- `Country` (`*string`) — tag ``json:"country,omitempty"``: Country is the country name.
- `Phone` (`*string`) — tag ``json:"phone,omitempty"``: Phone is the landline phone number.
- `MobilePhone` (`*string`) — tag ``json:"mobilePhone,omitempty"``: MobilePhone is the mobile phone number.

**Métodos:**

```go
func (PaymentCardHolder) Format(f fmt.State, _ rune)
```

- **Parâmetros:** `f fmt.State`, `_ rune`

Format redacts cardholder personal data for all fmt verbs.

```go
func (PaymentCardHolder) GoString() string
```

- **Retornos:** `string`

GoString redacts cardholder personal data in %#v formatting.

```go
func (PaymentCardHolder) LogValue() slog.Value
```

- **Retornos:** `slog.Value`

LogValue redacts cardholder personal data in structured slog output.

```go
func (PaymentCardHolder) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON redacts cardholder personal data when serialized outside the SDK.

```go
func (PaymentCardHolder) String() string
```

- **Retornos:** `string`

String redacts cardholder personal data.

#### `type PaymentChargeback` (struct)

```go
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
```

PaymentChargeback represents chargeback details attached to a payment or
installment.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the unique chargeback identifier.
- `Payment` (`string`) — tag ``json:"payment"``: Payment is the associated payment identifier.
- `Installment` (`string`) — tag ``json:"installment"``: Installment is the associated installment identifier, if any.
- `CustomerAccount` (`string`) — tag ``json:"customerAccount"``: CustomerAccount is the customer account identifier.
- `Status` (`ChargebackStatus`) — tag ``json:"status"``: Status is the current chargeback status.
- `Reason` (`ChargebackReason`) — tag ``json:"reason"``: Reason is the chargeback reason code.
- `DisputeStartDate` (`Date`) — tag ``json:"disputeStartDate"``: DisputeStartDate is the date the dispute started (YYYY-MM-DD).
- `Value` (`*Money`) — tag ``json:"value"``: Value is the disputed amount in BRL.
- `PaymentDate` (`Date`) — tag ``json:"paymentDate"``: PaymentDate is the original payment date (YYYY-MM-DD).
- `CreditCard` (`*ChargebackCreditCard`) — tag ``json:"creditCard"``: CreditCard holds masked card details for the chargeback.
- `DisputeStatus` (`ChargebackDisputeStatus`) — tag ``json:"disputeStatus"``: DisputeStatus is the status of the dispute, if opened.
- `DeadlineToSendDisputeDocuments` (`Date`) — tag ``json:"deadlineToSendDisputeDocuments"``: DeadlineToSendDisputeDocuments is the deadline date to submit evidence (YYYY-MM-DD).

#### `type PaymentCheckoutConfig` (struct)

```go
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
```

PaymentCheckoutConfig holds invoice customization settings
(GET/POST /v3/myAccount/paymentCheckoutConfig/).

**Campos:**

- `Object` (`string`) — tag ``json:"object,omitempty"``: Object is the Asaas resource type, when returned.
- `LogoBackgroundColor` (`string`) — tag ``json:"logoBackgroundColor"``: LogoBackgroundColor is the hex background color behind the logo.
- `InfoBackgroundColor` (`string`) — tag ``json:"infoBackgroundColor"``: InfoBackgroundColor is the hex background color for info sections.
- `FontColor` (`string`) — tag ``json:"fontColor"``: FontColor is the hex font color.
- `Enabled` (`bool`) — tag ``json:"enabled"``: Enabled reports whether customization is active.
- `LogoURL` (`string`) — tag ``json:"logoUrl"``: LogoURL is the stored logo image URL.
- `Observations` (`string`) — tag ``json:"observations"``: Observations holds approval notes, if any.
- `Status` (`string`) — tag ``json:"status"``: Status is the customization approval status.

#### `type PaymentCheckoutConfigSave` (struct)

```go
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
```

PaymentCheckoutConfigSave holds multipart parameters for
POST /v3/myAccount/paymentCheckoutConfig/.

**Campos:**

- `LogoBackgroundColor` (`string`): LogoBackgroundColor sets the hex logo background color (required).
- `InfoBackgroundColor` (`string`): InfoBackgroundColor sets the hex info background color (required).
- `FontColor` (`string`): FontColor sets the hex font color (required).
- `Enabled` (`*bool`): Enabled activates or deactivates customization.
- `LogoFile` (`*UploadFile`): LogoFile is the optional logo image file to upload.

#### `type PaymentCreate` (struct)

```go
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
```

PaymentCreate holds the parameters for creating a new [Payment]
(POST /v3/payments and POST /v3/lean/payments).

**Campos:**

- `Customer` (`string`) — tag ``json:"customer"``: Customer is the unique Asaas customer identifier (required).
- `BillingType` (`BillingType`) — tag ``json:"billingType"``: BillingType is the payment method (required).
- `Value` (`Money`) — tag ``json:"value"``: Value is the charge amount in BRL (required).
- `DueDate` (`Date`) — tag ``json:"dueDate"``: DueDate is the charge due date in YYYY-MM-DD (required).
- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description is the charge description (up to 500 characters).
- `DaysAfterDueDateToRegistrationCancellation` (`*int`) — tag ``json:"daysAfterDueDateToRegistrationCancellation,omitempty"``: DaysAfterDueDateToRegistrationCancellation cancels unpaid boletos after N days.
- `ExternalReference` (`*string`) — tag ``json:"externalReference,omitempty"``: ExternalReference is the caller's external identifier for the charge.
- `InstallmentCount` (`*int`) — tag ``json:"installmentCount,omitempty"``: InstallmentCount creates an installment plan with this number of parcels.
- `TotalValue` (`*Money`) — tag ``json:"totalValue,omitempty"``: TotalValue sets the total installment plan amount in BRL.
- `InstallmentValue` (`*Money`) — tag ``json:"installmentValue,omitempty"``: InstallmentValue sets the amount of each parcel in BRL.
- `Discount` (`*PaymentDiscount`) — tag ``json:"discount,omitempty"``: Discount configures early-payment discount rules.
- `Interest` (`*PaymentInterest`) — tag ``json:"interest,omitempty"``: Interest configures monthly late-payment interest.
- `Fine` (`*PaymentFine`) — tag ``json:"fine,omitempty"``: Fine configures late-payment fine.
- `PostalService` (`*bool`) — tag ``json:"postalService,omitempty"``: PostalService enables mailing the bank slip via Correios when true.
- `Split` (`[]PaymentSplitRequest`) — tag ``json:"split,omitempty"``: Split configures payment split destinations.
- `Callback` (`*PaymentCallback`) — tag ``json:"callback,omitempty"``: Callback configures post-payment redirect behavior.
- `PixAutomaticAuthorizationID` (`*string`) — tag ``json:"pixAutomaticAuthorizationId,omitempty"``: PixAutomaticAuthorizationID links the charge to a Pix Automático authorization.

**Métodos:**

```go
func (in PaymentCreate) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [PaymentCreate] omitting an uninitialized Value so
`"value": null` is never emitted.

#### `type PaymentCreateWithCreditCard` (struct)

```go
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
```

PaymentCreateWithCreditCard holds the parameters for creating a credit card
charge immediately (POST /v3/payments/ and POST /v3/lean/payments/).
Formatting and logging methods redact all sensitive card, token, and holder data.

**Campos:**

- `Customer` (`string`) — tag ``json:"customer"``: Customer is the unique Asaas customer identifier (required).
- `BillingType` (`BillingType`) — tag ``json:"billingType"``: BillingType is the payment method, typically [BillingTypeCreditCard] (required).
- `Value` (`Money`) — tag ``json:"value"``: Value is the charge amount in BRL (required).
- `DueDate` (`Date`) — tag ``json:"dueDate"``: DueDate is the charge due date in YYYY-MM-DD (required).
- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description is the charge description.
- `DaysAfterDueDateToRegistrationCancellation` (`*int`) — tag ``json:"daysAfterDueDateToRegistrationCancellation,omitempty"``: DaysAfterDueDateToRegistrationCancellation cancels unpaid charges after N days.
- `ExternalReference` (`*string`) — tag ``json:"externalReference,omitempty"``: ExternalReference is the caller's external identifier.
- `InstallmentCount` (`*int`) — tag ``json:"installmentCount,omitempty"``: InstallmentCount creates an installment plan with this number of parcels.
- `TotalValue` (`*Money`) — tag ``json:"totalValue,omitempty"``: TotalValue sets the total installment plan amount in BRL.
- `InstallmentValue` (`*Money`) — tag ``json:"installmentValue,omitempty"``: InstallmentValue sets the amount of each parcel in BRL.
- `Discount` (`*PaymentDiscount`) — tag ``json:"discount,omitempty"``: Discount configures early-payment discount rules.
- `Interest` (`*PaymentInterest`) — tag ``json:"interest,omitempty"``: Interest configures monthly late-payment interest.
- `Fine` (`*PaymentFine`) — tag ``json:"fine,omitempty"``: Fine configures late-payment fine.
- `PostalService` (`*bool`) — tag ``json:"postalService,omitempty"``: PostalService enables mailing via Correios when true.
- `Split` (`[]PaymentSplitRequest`) — tag ``json:"split,omitempty"``: Split configures payment split destinations.
- `Callback` (`*PaymentCallback`) — tag ``json:"callback,omitempty"``: Callback configures post-payment redirect behavior.
- `PixAutomaticAuthorizationID` (`*string`) — tag ``json:"pixAutomaticAuthorizationId,omitempty"``: PixAutomaticAuthorizationID links the charge to a Pix Automático authorization.
- `CreditCard` (`*CreditCard`) — tag ``json:"creditCard,omitempty"``: CreditCard holds raw credit card details when not using CreditCardToken.
- `CreditCardHolderInfo` (`*CreditCardHolderInfo`) — tag ``json:"creditCardHolderInfo,omitempty"``: CreditCardHolderInfo holds cardholder billing details when not using CreditCardToken.
- `CreditCardToken` (`*string`) — tag ``json:"creditCardToken,omitempty"``: CreditCardToken charges a previously tokenized card.
- `AuthorizeOnly` (`*bool`) — tag ``json:"authorizeOnly,omitempty"``: AuthorizeOnly pre-authorizes the card without capturing immediately when true.
- `RemoteIP` (`string`) — tag ``json:"remoteIp"``: RemoteIP is the customer IP address (required).
- `ThreeDSecure` (`*CreditCardThreeDSecure`) — tag ``json:"threeDSecure,omitempty"``: ThreeDSecure configures 3DS2 challenge callback settings.
- `DeviceInfo` (`*CreditCardDeviceInfo`) — tag ``json:"deviceInfo,omitempty"``: DeviceInfo holds browser telemetry for 3DS2 authentication.

**Métodos:**

```go
func (PaymentCreateWithCreditCard) Format(f fmt.State, _ rune)
```

- **Parâmetros:** `f fmt.State`, `_ rune`

Format redacts sensitive card, token, and holder fields for all fmt verbs.

```go
func (PaymentCreateWithCreditCard) GoString() string
```

- **Retornos:** `string`

GoString redacts sensitive card, token, and holder fields in %#v formatting.

```go
func (PaymentCreateWithCreditCard) LogValue() slog.Value
```

- **Retornos:** `slog.Value`

LogValue redacts sensitive card, token, and holder fields in slog output.

```go
func (PaymentCreateWithCreditCard) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON redacts sensitive card, token, and holder fields outside the SDK.

```go
func (PaymentCreateWithCreditCard) String() string
```

- **Retornos:** `string`

String redacts sensitive card, token, and holder fields.

#### `type PaymentCreationDailyLimit` (struct)

```go
type PaymentCreationDailyLimit struct {
	// Limit is the maximum number of charges allowed per day.
	Limit int64 `json:"limit"`
	// Used is the number of charges created today.
	Used int64 `json:"used"`
	// WasReached reports whether the daily limit has been reached.
	WasReached bool `json:"wasReached"`
}
```

PaymentCreationDailyLimit holds daily charge creation quota counters.

**Campos:**

- `Limit` (`int64`) — tag ``json:"limit"``: Limit is the maximum number of charges allowed per day.
- `Used` (`int64`) — tag ``json:"used"``: Used is the number of charges created today.
- `WasReached` (`bool`) — tag ``json:"wasReached"``: WasReached reports whether the daily limit has been reached.

#### `type PaymentCreationLimits` (struct)

```go
type PaymentCreationLimits struct {
	// Daily holds the daily charge creation limit.
	Daily PaymentCreationDailyLimit `json:"daily"`
}
```

PaymentCreationLimits groups charge creation limits.

**Campos:**

- `Daily` (`PaymentCreationDailyLimit`) — tag ``json:"daily"``: Daily holds the daily charge creation limit.

#### `type PaymentDeleteResult` (struct)

```go
type PaymentDeleteResult struct {
	// ID is the unique identifier of the deleted payment.
	ID string `json:"id"`
	// Deleted reports whether the payment was removed.
	Deleted bool `json:"deleted"`
}
```

PaymentDeleteResult holds the confirmation returned when deleting a payment.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the unique identifier of the deleted payment.
- `Deleted` (`bool`) — tag ``json:"deleted"``: Deleted reports whether the payment was removed.

#### `type PaymentDiscount` (struct)

```go
type PaymentDiscount struct {
	// Value is the discount amount or percentage.
	Value *Decimal `json:"value,omitempty"`
	// DueDateLimitDays is the number of days before due date the discount applies.
	DueDateLimitDays *int `json:"dueDateLimitDays,omitempty"`
	// Type selects whether Value is fixed or a percentage.
	Type *DiscountType `json:"type,omitempty"`
}
```

PaymentDiscount configures or reports an early-payment discount on a charge.
Value uses [Decimal] because it represents either a fixed amount or a
percentage depending on Type.

**Campos:**

- `Value` (`*Decimal`) — tag ``json:"value,omitempty"``: Value is the discount amount or percentage.
- `DueDateLimitDays` (`*int`) — tag ``json:"dueDateLimitDays,omitempty"``: DueDateLimitDays is the number of days before due date the discount applies.
- `Type` (`*DiscountType`) — tag ``json:"type,omitempty"``: Type selects whether Value is fixed or a percentage.

#### `type PaymentDocument` (struct)

```go
type PaymentDocument struct {
	// Object is the Asaas resource type ("paymentDocument").
	Object string `json:"object"`
	// ID is the unique document identifier.
	ID string `json:"id"`
	// Name is the display name of the document.
	Name string `json:"name"`
	// Type is the document category.
	Type PaymentDocumentType `json:"type"`
	// AvailableAfterPayment reports whether the file is released only after payment.
	AvailableAfterPayment bool `json:"availableAfterPayment"`
	// File holds metadata and links for the uploaded file.
	File *PaymentDocumentFile `json:"file"`
	// Deleted reports whether the document was removed.
	Deleted bool `json:"deleted"`
}
```

PaymentDocument represents a document attached to an Asaas payment.

**Campos:**

- `Object` (`string`) — tag ``json:"object"``: Object is the Asaas resource type ("paymentDocument").
- `ID` (`string`) — tag ``json:"id"``: ID is the unique document identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the display name of the document.
- `Type` (`PaymentDocumentType`) — tag ``json:"type"``: Type is the document category.
- `AvailableAfterPayment` (`bool`) — tag ``json:"availableAfterPayment"``: AvailableAfterPayment reports whether the file is released only after payment.
- `File` (`*PaymentDocumentFile`) — tag ``json:"file"``: File holds metadata and links for the uploaded file.
- `Deleted` (`bool`) — tag ``json:"deleted"``: Deleted reports whether the document was removed.

#### `type PaymentDocumentDeleteResult` (struct)

```go
type PaymentDocumentDeleteResult struct {
	// ID is the unique identifier of the deleted document.
	ID string `json:"id"`
	// Deleted reports whether the document was removed.
	Deleted bool `json:"deleted"`
}
```

PaymentDocumentDeleteResult holds the confirmation returned when deleting a
payment document.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the unique identifier of the deleted document.
- `Deleted` (`bool`) — tag ``json:"deleted"``: Deleted reports whether the document was removed.

#### `type PaymentDocumentFile` (struct)

```go
type PaymentDocumentFile struct {
	// PublicID is the public file token in Asaas.
	PublicID string `json:"publicId"`
	// OriginalName is the uploaded original filename.
	OriginalName string `json:"originalName"`
	// Size is the file size in bytes.
	Size int64 `json:"size"`
	// Extension is the file extension without a leading dot.
	Extension string `json:"extension"`
	// PreviewURL is the URL to preview the file.
	PreviewURL string `json:"previewUrl"`
	// DownloadURL is the URL to download the file.
	DownloadURL string `json:"downloadUrl"`
}
```

PaymentDocumentFile holds stored file metadata for a [PaymentDocument].

**Campos:**

- `PublicID` (`string`) — tag ``json:"publicId"``: PublicID is the public file token in Asaas.
- `OriginalName` (`string`) — tag ``json:"originalName"``: OriginalName is the uploaded original filename.
- `Size` (`int64`) — tag ``json:"size"``: Size is the file size in bytes.
- `Extension` (`string`) — tag ``json:"extension"``: Extension is the file extension without a leading dot.
- `PreviewURL` (`string`) — tag ``json:"previewUrl"``: PreviewURL is the URL to preview the file.
- `DownloadURL` (`string`) — tag ``json:"downloadUrl"``: DownloadURL is the URL to download the file.

#### `type PaymentDocumentType` (named)

```go
type PaymentDocumentType string
```

PaymentDocumentType identifies the category of a document attached to a
payment. It is a typed string so new types decode without error.

#### `type PaymentDocumentUpdate` (struct)

```go
type PaymentDocumentUpdate struct {
	// AvailableAfterPayment updates whether the file is released only after payment.
	AvailableAfterPayment bool `json:"availableAfterPayment"`
	// Type updates the document category.
	Type PaymentDocumentType `json:"type"`
}
```

PaymentDocumentUpdate holds the fields to update on a payment document
(PUT /v3/payments/{id}/documents/{documentId}).

**Campos:**

- `AvailableAfterPayment` (`bool`) — tag ``json:"availableAfterPayment"``: AvailableAfterPayment updates whether the file is released only after payment.
- `Type` (`PaymentDocumentType`) — tag ``json:"type"``: Type updates the document category.

#### `type PaymentDocumentUpload` (struct)

```go
type PaymentDocumentUpload struct {
	// AvailableAfterPayment restricts customer access until the payment is settled.
	AvailableAfterPayment bool
	// Type is the document category (required).
	Type PaymentDocumentType
	// File is the streaming file source to upload (required).
	File UploadFile
}
```

PaymentDocumentUpload holds the multipart form fields and file for uploading
a document to a payment (POST /v3/payments/{id}/documents).

**Campos:**

- `AvailableAfterPayment` (`bool`): AvailableAfterPayment restricts customer access until the payment is settled.
- `Type` (`PaymentDocumentType`): Type is the document category (required).
- `File` (`UploadFile`): File is the streaming file source to upload (required).

#### `type PaymentDunning` (struct)

```go
type PaymentDunning struct {
	// ID is the unique dunning identifier.
	ID string `json:"id"`
	// DunningNumber is the sequential dunning number.
	DunningNumber int `json:"dunningNumber"`
	// Status is the current dunning status.
	Status string `json:"status"`
	// Type is the dunning type (e.g. "CREDIT_BUREAU").
	Type string `json:"type"`
	// Payment is the overdue payment identifier.
	Payment string `json:"payment"`
	// RequestDate is the date the dunning was requested (YYYY-MM-DD).
	RequestDate Date `json:"requestDate"`
	// Description is the dunning description.
	Description string `json:"description"`
	// Value is the gross charge amount in BRL.
	Value Money `json:"value"`
	// FeeValue is the dunning fee in BRL.
	FeeValue *Money `json:"feeValue"`
	// NetValue is the net recoverable amount in BRL.
	NetValue *Money `json:"netValue"`
	// ReceivedInCashFeeValue is the fee when paid in cash, in BRL.
	ReceivedInCashFeeValue *Money `json:"receivedInCashFeeValue"`
	// DenialReason explains why the dunning was denied, if any.
	DenialReason string `json:"denialReason"`
	// CancellationFeeValue is the cancellation fee in BRL.
	CancellationFeeValue *Money `json:"cancellationFeeValue"`
	// CanBeCancelled reports whether the dunning can be canceled.
	CanBeCancelled bool `json:"canBeCancelled"`
	// CannotBeCancelledReason explains why it cannot be canceled.
	CannotBeCancelledReason string `json:"cannotBeCancelledReason"`
	// IsNecessaryResendDocumentation reports whether documents must be resent.
	IsNecessaryResendDocumentation bool `json:"isNecessaryResendDocumentation"`
}
```

PaymentDunning represents a debt collection / negativação record
(/v3/paymentDunnings).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the unique dunning identifier.
- `DunningNumber` (`int`) — tag ``json:"dunningNumber"``: DunningNumber is the sequential dunning number.
- `Status` (`string`) — tag ``json:"status"``: Status is the current dunning status.
- `Type` (`string`) — tag ``json:"type"``: Type is the dunning type (e.g. "CREDIT_BUREAU").
- `Payment` (`string`) — tag ``json:"payment"``: Payment is the overdue payment identifier.
- `RequestDate` (`Date`) — tag ``json:"requestDate"``: RequestDate is the date the dunning was requested (YYYY-MM-DD).
- `Description` (`string`) — tag ``json:"description"``: Description is the dunning description.
- `Value` (`Money`) — tag ``json:"value"``: Value is the gross charge amount in BRL.
- `FeeValue` (`*Money`) — tag ``json:"feeValue"``: FeeValue is the dunning fee in BRL.
- `NetValue` (`*Money`) — tag ``json:"netValue"``: NetValue is the net recoverable amount in BRL.
- `ReceivedInCashFeeValue` (`*Money`) — tag ``json:"receivedInCashFeeValue"``: ReceivedInCashFeeValue is the fee when paid in cash, in BRL.
- `DenialReason` (`string`) — tag ``json:"denialReason"``: DenialReason explains why the dunning was denied, if any.
- `CancellationFeeValue` (`*Money`) — tag ``json:"cancellationFeeValue"``: CancellationFeeValue is the cancellation fee in BRL.
- `CanBeCancelled` (`bool`) — tag ``json:"canBeCancelled"``: CanBeCancelled reports whether the dunning can be canceled.
- `CannotBeCancelledReason` (`string`) — tag ``json:"cannotBeCancelledReason"``: CannotBeCancelledReason explains why it cannot be canceled.
- `IsNecessaryResendDocumentation` (`bool`) — tag ``json:"isNecessaryResendDocumentation"``: IsNecessaryResendDocumentation reports whether documents must be resent.

#### `type PaymentDunningAvailablePayment` (struct)

```go
type PaymentDunningAvailablePayment struct {
	// Payment is the payment identifier.
	Payment string `json:"payment"`
	// Customer is the customer identifier.
	Customer string `json:"customer"`
	// Value is the payment amount in BRL.
	Value Money `json:"value"`
	// Status is the payment status.
	Status PaymentStatus `json:"status"`
	// BillingType is the payment method.
	BillingType BillingType `json:"billingType"`
	// DueDate is the due date string.
	DueDate string `json:"dueDate"`
	// TypeSimulations lists available dunning types and fees.
	TypeSimulations []PaymentDunningTypeSimulation `json:"typeSimulations"`
}
```

PaymentDunningAvailablePayment describes an overdue payment eligible for
dunning (GET /v3/paymentDunnings/paymentsAvailableForDunning).

**Campos:**

- `Payment` (`string`) — tag ``json:"payment"``: Payment is the payment identifier.
- `Customer` (`string`) — tag ``json:"customer"``: Customer is the customer identifier.
- `Value` (`Money`) — tag ``json:"value"``: Value is the payment amount in BRL.
- `Status` (`PaymentStatus`) — tag ``json:"status"``: Status is the payment status.
- `BillingType` (`BillingType`) — tag ``json:"billingType"``: BillingType is the payment method.
- `DueDate` (`string`) — tag ``json:"dueDate"``: DueDate is the due date string.
- `TypeSimulations` (`[]PaymentDunningTypeSimulation`) — tag ``json:"typeSimulations"``: TypeSimulations lists available dunning types and fees.

#### `type PaymentDunningCreate` (struct)

```go
type PaymentDunningCreate struct {
	// Payment is the overdue payment identifier (required).
	Payment string
	// Type is the dunning type (required, e.g. "CREDIT_BUREAU").
	Type string
	// Description is an optional description.
	Description string
	// CustomerName is the debtor full name (required).
	CustomerName string
	// CustomerCPFCNPJ is the debtor CPF or CNPJ (required).
	CustomerCPFCNPJ string
	// CustomerPrimaryPhone is the debtor primary phone (required).
	CustomerPrimaryPhone string
	// CustomerSecondaryPhone is an optional secondary phone.
	CustomerSecondaryPhone string
	// CustomerPostalCode is the debtor postal code (required).
	CustomerPostalCode string
	// CustomerAddress is the debtor street address (required).
	CustomerAddress string
	// CustomerAddressNumber is the debtor street number (required).
	CustomerAddressNumber string
	// CustomerComplement is an optional address complement.
	CustomerComplement string
	// CustomerProvince is the debtor neighborhood (required).
	CustomerProvince string
	// Documents holds optional supporting files streamed as multipart.
	Documents []UploadFile
}
```

PaymentDunningCreate holds multipart parameters for requesting a payment
dunning (POST /v3/paymentDunnings).

**Campos:**

- `Payment` (`string`): Payment is the overdue payment identifier (required).
- `Type` (`string`): Type is the dunning type (required, e.g. "CREDIT_BUREAU").
- `Description` (`string`): Description is an optional description.
- `CustomerName` (`string`): CustomerName is the debtor full name (required).
- `CustomerCPFCNPJ` (`string`): CustomerCPFCNPJ is the debtor CPF or CNPJ (required).
- `CustomerPrimaryPhone` (`string`): CustomerPrimaryPhone is the debtor primary phone (required).
- `CustomerSecondaryPhone` (`string`): CustomerSecondaryPhone is an optional secondary phone.
- `CustomerPostalCode` (`string`): CustomerPostalCode is the debtor postal code (required).
- `CustomerAddress` (`string`): CustomerAddress is the debtor street address (required).
- `CustomerAddressNumber` (`string`): CustomerAddressNumber is the debtor street number (required).
- `CustomerComplement` (`string`): CustomerComplement is an optional address complement.
- `CustomerProvince` (`string`): CustomerProvince is the debtor neighborhood (required).
- `Documents` (`[]UploadFile`): Documents holds optional supporting files streamed as multipart.

#### `type PaymentDunningHistoryEvent` (struct)

```go
type PaymentDunningHistoryEvent struct {
	// Status is the event status.
	Status string `json:"status"`
	// Description describes the event.
	Description string `json:"description"`
	// EventDate is the event timestamp.
	EventDate string `json:"eventDate"`
}
```

PaymentDunningHistoryEvent represents one event in a dunning's history
(GET /v3/paymentDunnings/{id}/history).

**Campos:**

- `Status` (`string`) — tag ``json:"status"``: Status is the event status.
- `Description` (`string`) — tag ``json:"description"``: Description describes the event.
- `EventDate` (`string`) — tag ``json:"eventDate"``: EventDate is the event timestamp.

#### `type PaymentDunningListOptions` (struct)

```go
type PaymentDunningListOptions struct {
	// ListOptions holds pagination parameters.
	ListOptions
	// RequestStartDate filters by requestStartDate (YYYY-MM-DD).
	RequestStartDate Date
	// RequestEndDate filters by requestEndDate (YYYY-MM-DD).
	RequestEndDate Date
	// Status filters by dunning status.
	Status string
	// Type filters by dunning type.
	Type string
	// Payment filters by payment identifier.
	Payment string
}
```

PaymentDunningListOptions configures pagination and filters for
GET /v3/paymentDunnings.

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions holds pagination parameters.
- `RequestStartDate` (`Date`): RequestStartDate filters by requestStartDate (YYYY-MM-DD).
- `RequestEndDate` (`Date`): RequestEndDate filters by requestEndDate (YYYY-MM-DD).
- `Status` (`string`): Status filters by dunning status.
- `Type` (`string`): Type filters by dunning type.
- `Payment` (`string`): Payment filters by payment identifier.

#### `type PaymentDunningPartialPayment` (struct)

```go
type PaymentDunningPartialPayment struct {
	// Value is the received amount in BRL.
	Value Money `json:"value"`
	// Description is the payment description.
	Description string `json:"description"`
	// PaymentDate is the payment date string.
	PaymentDate string `json:"paymentDate"`
}
```

PaymentDunningPartialPayment represents a partial payment received during a
dunning (GET /v3/paymentDunnings/{id}/partialPayments).

**Campos:**

- `Value` (`Money`) — tag ``json:"value"``: Value is the received amount in BRL.
- `Description` (`string`) — tag ``json:"description"``: Description is the payment description.
- `PaymentDate` (`string`) — tag ``json:"paymentDate"``: PaymentDate is the payment date string.

#### `type PaymentDunningSimulateResponse` (struct)

```go
type PaymentDunningSimulateResponse struct {
	// Payment is the simulated payment identifier.
	Payment string `json:"payment"`
	// Value is the payment amount in BRL.
	Value Money `json:"value"`
	// TypeSimulations lists eligibility and fees per dunning type.
	TypeSimulations []PaymentDunningTypeSimulation `json:"typeSimulations"`
}
```

PaymentDunningSimulateResponse holds simulation results for a payment
(POST /v3/paymentDunnings/simulate).

**Campos:**

- `Payment` (`string`) — tag ``json:"payment"``: Payment is the simulated payment identifier.
- `Value` (`Money`) — tag ``json:"value"``: Value is the payment amount in BRL.
- `TypeSimulations` (`[]PaymentDunningTypeSimulation`) — tag ``json:"typeSimulations"``: TypeSimulations lists eligibility and fees per dunning type.

#### `type PaymentDunningTypeSimulation` (struct)

```go
type PaymentDunningTypeSimulation struct {
	// Type is the dunning type.
	Type string `json:"type"`
	// IsAllowed reports whether this dunning type is allowed.
	IsAllowed bool `json:"isAllowed"`
	// NotAllowedReason explains why it is not allowed, if any.
	NotAllowedReason string `json:"notAllowedReason"`
	// FeeValue is the fee in BRL.
	FeeValue *Money `json:"feeValue"`
	// NetValue is the net value in BRL.
	NetValue *Money `json:"netValue"`
	// StartDate is the estimated start date.
	StartDate string `json:"startDate"`
}
```

PaymentDunningTypeSimulation holds fee and eligibility for one dunning type.

**Campos:**

- `Type` (`string`) — tag ``json:"type"``: Type is the dunning type.
- `IsAllowed` (`bool`) — tag ``json:"isAllowed"``: IsAllowed reports whether this dunning type is allowed.
- `NotAllowedReason` (`string`) — tag ``json:"notAllowedReason"``: NotAllowedReason explains why it is not allowed, if any.
- `FeeValue` (`*Money`) — tag ``json:"feeValue"``: FeeValue is the fee in BRL.
- `NetValue` (`*Money`) — tag ``json:"netValue"``: NetValue is the net value in BRL.
- `StartDate` (`string`) — tag ``json:"startDate"``: StartDate is the estimated start date.

#### `type PaymentEscrow` (struct)

```go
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
```

PaymentEscrow represents escrow hold details attached to a payment.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the unique escrow identifier.
- `Status` (`EscrowStatus`) — tag ``json:"status"``: Status is the current escrow status.
- `ExpirationDate` (`Date`) — tag ``json:"expirationDate"``: ExpirationDate is the escrow expiration date (YYYY-MM-DD).
- `FinishDate` (`Date`) — tag ``json:"finishDate"``: FinishDate is the date the escrow finished (YYYY-MM-DD).
- `FinishReason` (`EscrowFinishReason`) — tag ``json:"finishReason"``: FinishReason explains why the escrow finished.

#### `type PaymentFine` (struct)

```go
type PaymentFine struct {
	// Value is the fine amount or percentage.
	Value *Decimal `json:"value,omitempty"`
	// Type selects whether Value is fixed or a percentage.
	Type *FineType `json:"type,omitempty"`
}
```

PaymentFine configures or reports a late-payment fine on a charge.
Value uses [Decimal] because it represents either a fixed amount or a
percentage depending on Type.

**Campos:**

- `Value` (`*Decimal`) — tag ``json:"value,omitempty"``: Value is the fine amount or percentage.
- `Type` (`*FineType`) — tag ``json:"type,omitempty"``: Type selects whether Value is fixed or a percentage.

#### `type PaymentIdentificationField` (struct)

```go
type PaymentIdentificationField struct {
	// IdentificationField is the bank slip digitable line (linha digitável).
	IdentificationField string `json:"identificationField"`
	// NossoNumero is the unique bank slip identification number.
	NossoNumero string `json:"nossoNumero"`
	// BarCode is the bank slip numeric barcode.
	BarCode string `json:"barCode"`
}
```

PaymentIdentificationField holds bank slip digitable line and barcode details
returned by GET /v3/payments/{id}/identificationField.

**Campos:**

- `IdentificationField` (`string`) — tag ``json:"identificationField"``: IdentificationField is the bank slip digitable line (linha digitável).
- `NossoNumero` (`string`) — tag ``json:"nossoNumero"``: NossoNumero is the unique bank slip identification number.
- `BarCode` (`string`) — tag ``json:"barCode"``: BarCode is the bank slip numeric barcode.

#### `type PaymentInterest` (struct)

```go
type PaymentInterest struct {
	// Value is the monthly interest percentage.
	Value *Decimal `json:"value,omitempty"`
}
```

PaymentInterest configures or reports monthly interest for late payments.
Value uses [Decimal] because it is a percentage rate.

**Campos:**

- `Value` (`*Decimal`) — tag ``json:"value,omitempty"``: Value is the monthly interest percentage.

#### `type PaymentLimits` (struct)

```go
type PaymentLimits struct {
	// Creation holds charge creation limits.
	Creation PaymentCreationLimits `json:"creation"`
}
```

PaymentLimits holds the charge limits returned by GET /v3/payments/limits.

**Campos:**

- `Creation` (`PaymentCreationLimits`) — tag ``json:"creation"``: Creation holds charge creation limits.

#### `type PaymentLink` (struct)

```go
type PaymentLink struct {
	// ID is the unique payment link identifier.
	ID string `json:"id"`
	// Name is the public title of the payment link.
	Name string `json:"name"`
	// Value is the optional fixed amount in BRL (nil when open-value).
	Value *Money `json:"value"`
	// Active reports whether the link accepts payments.
	Active bool `json:"active"`
	// ChargeType is the type of charge created by this link.
	ChargeType ChargeType `json:"chargeType"`
	// URL is the public checkout URL for the link.
	URL string `json:"url"`
	// BillingType is the allowed payment method.
	BillingType BillingType `json:"billingType"`
	// SubscriptionCycle is the billing cycle when ChargeType is RECURRENT.
	SubscriptionCycle SubscriptionCycle `json:"subscriptionCycle"`
	// Description is the link description shown to buyers.
	Description string `json:"description"`
	// EndDate is the optional expiration date (YYYY-MM-DD).
	EndDate Date `json:"endDate"`
	// Deleted reports whether the link was soft-deleted.
	Deleted bool `json:"deleted"`
	// ViewCount is how many times the link has been viewed.
	ViewCount int `json:"viewCount"`
	// MaxInstallmentCount is the maximum allowed installments.
	MaxInstallmentCount *int `json:"maxInstallmentCount"`
	// DueDateLimitDays is business days until boleto due date.
	DueDateLimitDays *int `json:"dueDateLimitDays"`
	// NotificationEnabled reports whether customer notifications are active.
	NotificationEnabled bool `json:"notificationEnabled"`
	// IsAddressRequired reports whether buyer address is mandatory.
	IsAddressRequired bool `json:"isAddressRequired"`
	// ExternalReference is the caller's external identifier.
	ExternalReference string `json:"externalReference"`
}
```

PaymentLink represents a hosted Asaas payment link resource.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the unique payment link identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the public title of the payment link.
- `Value` (`*Money`) — tag ``json:"value"``: Value is the optional fixed amount in BRL (nil when open-value).
- `Active` (`bool`) — tag ``json:"active"``: Active reports whether the link accepts payments.
- `ChargeType` (`ChargeType`) — tag ``json:"chargeType"``: ChargeType is the type of charge created by this link.
- `URL` (`string`) — tag ``json:"url"``: URL is the public checkout URL for the link.
- `BillingType` (`BillingType`) — tag ``json:"billingType"``: BillingType is the allowed payment method.
- `SubscriptionCycle` (`SubscriptionCycle`) — tag ``json:"subscriptionCycle"``: SubscriptionCycle is the billing cycle when ChargeType is RECURRENT.
- `Description` (`string`) — tag ``json:"description"``: Description is the link description shown to buyers.
- `EndDate` (`Date`) — tag ``json:"endDate"``: EndDate is the optional expiration date (YYYY-MM-DD).
- `Deleted` (`bool`) — tag ``json:"deleted"``: Deleted reports whether the link was soft-deleted.
- `ViewCount` (`int`) — tag ``json:"viewCount"``: ViewCount is how many times the link has been viewed.
- `MaxInstallmentCount` (`*int`) — tag ``json:"maxInstallmentCount"``: MaxInstallmentCount is the maximum allowed installments.
- `DueDateLimitDays` (`*int`) — tag ``json:"dueDateLimitDays"``: DueDateLimitDays is business days until boleto due date.
- `NotificationEnabled` (`bool`) — tag ``json:"notificationEnabled"``: NotificationEnabled reports whether customer notifications are active.
- `IsAddressRequired` (`bool`) — tag ``json:"isAddressRequired"``: IsAddressRequired reports whether buyer address is mandatory.
- `ExternalReference` (`string`) — tag ``json:"externalReference"``: ExternalReference is the caller's external identifier.

#### `type PaymentLinkCreate` (struct)

```go
type PaymentLinkCreate struct {
	// Name is the public title of the link (required).
	Name string `json:"name"`
	// Description is the optional description.
	Description *string `json:"description,omitempty"`
	// EndDate sets the optional expiration date (YYYY-MM-DD).
	EndDate *Date `json:"endDate,omitempty"`
	// Value sets a fixed BRL amount (omit for buyer-defined value).
	Value *Money `json:"value,omitempty"`
	// BillingType selects the allowed payment method (required).
	BillingType BillingType `json:"billingType"`
	// ChargeType selects detached, installment, or recurrent (required).
	ChargeType ChargeType `json:"chargeType"`
	// DueDateLimitDays sets business days for boleto expiration.
	DueDateLimitDays *int `json:"dueDateLimitDays,omitempty"`
	// SubscriptionCycle sets the recurrence cycle for RECURRENT links.
	SubscriptionCycle *SubscriptionCycle `json:"subscriptionCycle,omitempty"`
	// MaxInstallmentCount limits parcel count for INSTALLMENT links.
	MaxInstallmentCount *int `json:"maxInstallmentCount,omitempty"`
	// ExternalReference is the caller's external identifier.
	ExternalReference *string `json:"externalReference,omitempty"`
	// NotificationEnabled toggles customer notifications.
	NotificationEnabled *bool `json:"notificationEnabled,omitempty"`
	// Callback configures post-payment redirect behavior.
	Callback *PaymentCallback `json:"callback,omitempty"`
	// IsAddressRequired requires buyer address when true.
	IsAddressRequired *bool `json:"isAddressRequired,omitempty"`
	// Limit caps how many times the link can be paid.
	Limit *int `json:"limit,omitempty"`
}
```

PaymentLinkCreate holds parameters for creating a payment link
(POST /v3/paymentLinks).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the public title of the link (required).
- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description is the optional description.
- `EndDate` (`*Date`) — tag ``json:"endDate,omitempty"``: EndDate sets the optional expiration date (YYYY-MM-DD).
- `Value` (`*Money`) — tag ``json:"value,omitempty"``: Value sets a fixed BRL amount (omit for buyer-defined value).
- `BillingType` (`BillingType`) — tag ``json:"billingType"``: BillingType selects the allowed payment method (required).
- `ChargeType` (`ChargeType`) — tag ``json:"chargeType"``: ChargeType selects detached, installment, or recurrent (required).
- `DueDateLimitDays` (`*int`) — tag ``json:"dueDateLimitDays,omitempty"``: DueDateLimitDays sets business days for boleto expiration.
- `SubscriptionCycle` (`*SubscriptionCycle`) — tag ``json:"subscriptionCycle,omitempty"``: SubscriptionCycle sets the recurrence cycle for RECURRENT links.
- `MaxInstallmentCount` (`*int`) — tag ``json:"maxInstallmentCount,omitempty"``: MaxInstallmentCount limits parcel count for INSTALLMENT links.
- `ExternalReference` (`*string`) — tag ``json:"externalReference,omitempty"``: ExternalReference is the caller's external identifier.
- `NotificationEnabled` (`*bool`) — tag ``json:"notificationEnabled,omitempty"``: NotificationEnabled toggles customer notifications.
- `Callback` (`*PaymentCallback`) — tag ``json:"callback,omitempty"``: Callback configures post-payment redirect behavior.
- `IsAddressRequired` (`*bool`) — tag ``json:"isAddressRequired,omitempty"``: IsAddressRequired requires buyer address when true.
- `Limit` (`*int`) — tag ``json:"limit,omitempty"``: Limit caps how many times the link can be paid.

#### `type PaymentLinkDeleteResult` (struct)

```go
type PaymentLinkDeleteResult struct {
	// ID is the unique identifier of the deleted resource.
	ID string `json:"id"`
	// Deleted reports whether the resource was removed.
	Deleted bool `json:"deleted"`
}
```

PaymentLinkDeleteResult holds confirmation returned when deleting a payment
link or an attached image.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the unique identifier of the deleted resource.
- `Deleted` (`bool`) — tag ``json:"deleted"``: Deleted reports whether the resource was removed.

#### `type PaymentLinkImage` (struct)

```go
type PaymentLinkImage struct {
	// ID is the unique image identifier.
	ID string `json:"id"`
	// Main reports whether this is the primary display image.
	Main bool `json:"main"`
	// Image holds stored image file metadata.
	Image *PaymentLinkImageFile `json:"image"`
}
```

PaymentLinkImage represents an image attached to a payment link.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the unique image identifier.
- `Main` (`bool`) — tag ``json:"main"``: Main reports whether this is the primary display image.
- `Image` (`*PaymentLinkImageFile`) — tag ``json:"image"``: Image holds stored image file metadata.

#### `type PaymentLinkImageFile` (struct)

```go
type PaymentLinkImageFile struct {
	// OriginalName is the uploaded original filename.
	OriginalName string `json:"originalName"`
	// Size is the file size in bytes.
	Size int64 `json:"size"`
	// Extension is the file extension.
	Extension string `json:"extension"`
	// PreviewURL is the URL to preview the image.
	PreviewURL string `json:"previewUrl"`
	// DownloadURL is the URL to download the image.
	DownloadURL string `json:"downloadUrl"`
}
```

PaymentLinkImageFile holds stored file metadata for a [PaymentLinkImage].

**Campos:**

- `OriginalName` (`string`) — tag ``json:"originalName"``: OriginalName is the uploaded original filename.
- `Size` (`int64`) — tag ``json:"size"``: Size is the file size in bytes.
- `Extension` (`string`) — tag ``json:"extension"``: Extension is the file extension.
- `PreviewURL` (`string`) — tag ``json:"previewUrl"``: PreviewURL is the URL to preview the image.
- `DownloadURL` (`string`) — tag ``json:"downloadUrl"``: DownloadURL is the URL to download the image.

#### `type PaymentLinkImageUpload` (struct)

```go
type PaymentLinkImageUpload struct {
	// Main marks the uploaded image as primary when true.
	Main bool
	// Image is the streaming file source to upload (required).
	Image UploadFile
}
```

PaymentLinkImageUpload holds parameters for uploading an image to a payment
link (POST /v3/paymentLinks/{id}/images).

**Campos:**

- `Main` (`bool`): Main marks the uploaded image as primary when true.
- `Image` (`UploadFile`): Image is the streaming file source to upload (required).

#### `type PaymentLinkListOptions` (struct)

```go
type PaymentLinkListOptions struct {
	// ListOptions holds pagination parameters.
	ListOptions
	// Active filters by active status when non-nil.
	Active *bool
	// IncludeDeleted includes soft-deleted links when true.
	IncludeDeleted *bool
	// Name filters by payment link name.
	Name string
	// ExternalReference filters by external reference.
	ExternalReference string
}
```

PaymentLinkListOptions configures pagination and filters for listing payment
links (GET /v3/paymentLinks).

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions holds pagination parameters.
- `Active` (`*bool`): Active filters by active status when non-nil.
- `IncludeDeleted` (`*bool`): IncludeDeleted includes soft-deleted links when true.
- `Name` (`string`): Name filters by payment link name.
- `ExternalReference` (`string`): ExternalReference filters by external reference.

#### `type PaymentLinkUpdate` (struct)

```go
type PaymentLinkUpdate struct {
	// Name replaces the title when non-nil.
	Name *string `json:"name,omitempty"`
	// Description replaces the description when non-nil.
	Description *string `json:"description,omitempty"`
	// EndDate replaces the expiration date when non-nil.
	EndDate *Date `json:"endDate,omitempty"`
	// Value replaces the fixed BRL amount when non-nil.
	Value *Money `json:"value,omitempty"`
	// Active activates or deactivates the link when non-nil.
	Active *bool `json:"active,omitempty"`
	// BillingType replaces the billing type when non-nil.
	BillingType *BillingType `json:"billingType,omitempty"`
	// ChargeType replaces the charge type when non-nil.
	ChargeType *ChargeType `json:"chargeType,omitempty"`
	// DueDateLimitDays replaces due date limit days when non-nil.
	DueDateLimitDays *int `json:"dueDateLimitDays,omitempty"`
	// SubscriptionCycle replaces the recurrence cycle when non-nil.
	SubscriptionCycle *SubscriptionCycle `json:"subscriptionCycle,omitempty"`
	// MaxInstallmentCount replaces max installments when non-nil.
	MaxInstallmentCount *int `json:"maxInstallmentCount,omitempty"`
	// ExternalReference replaces the external reference when non-nil.
	ExternalReference *string `json:"externalReference,omitempty"`
	// NotificationEnabled toggles customer notifications when non-nil.
	NotificationEnabled *bool `json:"notificationEnabled,omitempty"`
	// Callback updates post-payment redirect settings when non-nil.
	Callback *PaymentCallback `json:"callback,omitempty"`
	// Limit updates maximum payment count when non-nil.
	Limit *int `json:"limit,omitempty"`
}
```

PaymentLinkUpdate holds fields to modify on an existing payment link
(PUT /v3/paymentLinks/{id}).

**Campos:**

- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name replaces the title when non-nil.
- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description replaces the description when non-nil.
- `EndDate` (`*Date`) — tag ``json:"endDate,omitempty"``: EndDate replaces the expiration date when non-nil.
- `Value` (`*Money`) — tag ``json:"value,omitempty"``: Value replaces the fixed BRL amount when non-nil.
- `Active` (`*bool`) — tag ``json:"active,omitempty"``: Active activates or deactivates the link when non-nil.
- `BillingType` (`*BillingType`) — tag ``json:"billingType,omitempty"``: BillingType replaces the billing type when non-nil.
- `ChargeType` (`*ChargeType`) — tag ``json:"chargeType,omitempty"``: ChargeType replaces the charge type when non-nil.
- `DueDateLimitDays` (`*int`) — tag ``json:"dueDateLimitDays,omitempty"``: DueDateLimitDays replaces due date limit days when non-nil.
- `SubscriptionCycle` (`*SubscriptionCycle`) — tag ``json:"subscriptionCycle,omitempty"``: SubscriptionCycle replaces the recurrence cycle when non-nil.
- `MaxInstallmentCount` (`*int`) — tag ``json:"maxInstallmentCount,omitempty"``: MaxInstallmentCount replaces max installments when non-nil.
- `ExternalReference` (`*string`) — tag ``json:"externalReference,omitempty"``: ExternalReference replaces the external reference when non-nil.
- `NotificationEnabled` (`*bool`) — tag ``json:"notificationEnabled,omitempty"``: NotificationEnabled toggles customer notifications when non-nil.
- `Callback` (`*PaymentCallback`) — tag ``json:"callback,omitempty"``: Callback updates post-payment redirect settings when non-nil.
- `Limit` (`*int`) — tag ``json:"limit,omitempty"``: Limit updates maximum payment count when non-nil.

#### `type PaymentLinksService` (struct)

```go
type PaymentLinksService struct {
	// client is the parent [Client] used to execute HTTP requests.
	client *Client
}
```

PaymentLinksService provides operations on Asaas payment links and their
images (/v3/paymentLinks). It is safe for concurrent use.

**Métodos:**

```go
func (s *PaymentLinksService) All(ctx context.Context, opts PaymentLinkListOptions) iter.Seq2[PaymentLink, error]
```

- **Parâmetros:** `ctx context.Context`, `opts PaymentLinkListOptions`
- **Retornos:** `iter.Seq2[PaymentLink, error]`

All returns a lazy [iter.Seq2] iterator over all [PaymentLink] resources
matching opts.

```go
func (s *PaymentLinksService) Create(ctx context.Context, in PaymentLinkCreate) (PaymentLink, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in PaymentLinkCreate`
- **Retornos:** `PaymentLink`, `*Response`, `error`

Create creates a new payment link (POST /v3/paymentLinks). Create is never
retried automatically.

```go
func (s *PaymentLinksService) Delete(ctx context.Context, id string) (PaymentLinkDeleteResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `PaymentLinkDeleteResult`, `*Response`, `error`

Delete removes a payment link (DELETE /v3/paymentLinks/{id}). It is never
retried automatically.

```go
func (s *PaymentLinksService) DeleteImage(ctx context.Context, paymentLinkID, imageID string) (PaymentLinkDeleteResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `paymentLinkID string`, `imageID string`
- **Retornos:** `PaymentLinkDeleteResult`, `*Response`, `error`

DeleteImage removes an image from a payment link
(DELETE /v3/paymentLinks/{paymentLinkId}/images/{imageId}). It is never
retried automatically.

```go
func (s *PaymentLinksService) Get(ctx context.Context, id string) (PaymentLink, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `PaymentLink`, `*Response`, `error`

Get retrieves a single [PaymentLink] by id (GET /v3/paymentLinks/{id}).

```go
func (s *PaymentLinksService) GetImage(ctx context.Context, paymentLinkID, imageID string) (PaymentLinkImage, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `paymentLinkID string`, `imageID string`
- **Retornos:** `PaymentLinkImage`, `*Response`, `error`

GetImage retrieves a single image attached to a payment link
(GET /v3/paymentLinks/{paymentLinkId}/images/{imageId}).

```go
func (s *PaymentLinksService) List(ctx context.Context, opts PaymentLinkListOptions) (Page[PaymentLink], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts PaymentLinkListOptions`
- **Retornos:** `Page[PaymentLink]`, `*Response`, `error`

List retrieves a [Page] of [PaymentLink] resources (GET /v3/paymentLinks).

```go
func (s *PaymentLinksService) ListImages(ctx context.Context, id string) (Page[PaymentLinkImage], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `Page[PaymentLinkImage]`, `*Response`, `error`

ListImages retrieves all images attached to payment link id
(GET /v3/paymentLinks/{id}/images).

```go
func (s *PaymentLinksService) Restore(ctx context.Context, id string) (PaymentLink, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `PaymentLink`, `*Response`, `error`

Restore restores a removed payment link (POST /v3/paymentLinks/{id}/restore).
It is never retried automatically.

```go
func (s *PaymentLinksService) SetMainImage(ctx context.Context, paymentLinkID, imageID string) (PaymentLinkImage, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `paymentLinkID string`, `imageID string`
- **Retornos:** `PaymentLinkImage`, `*Response`, `error`

SetMainImage marks imageID as the primary image of paymentLinkID
(PUT /v3/paymentLinks/{paymentLinkId}/images/{imageId}/setAsMain). It is
never retried automatically.

```go
func (s *PaymentLinksService) Update(ctx context.Context, id string, in PaymentLinkUpdate) (PaymentLink, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `in PaymentLinkUpdate`
- **Retornos:** `PaymentLink`, `*Response`, `error`

Update modifies an existing payment link (PUT /v3/paymentLinks/{id}). It is
never retried automatically.

```go
func (s *PaymentLinksService) UploadImage(ctx context.Context, id string, in PaymentLinkImageUpload) (PaymentLinkImage, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `in PaymentLinkImageUpload`
- **Retornos:** `PaymentLinkImage`, `*Response`, `error`

UploadImage streams an image file as multipart/form-data and attaches it to
payment link id (POST /v3/paymentLinks/{id}/images). It is never retried
automatically.

#### `type PaymentListOptions` (struct)

```go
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
```

PaymentListOptions configures pagination and filters for listing payments
(GET /v3/payments and GET /v3/lean/payments).

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions holds pagination parameters (Limit, Offset, MaxPages).
- `Customer` (`string`): Customer filters by customer identifier.
- `CustomerGroupName` (`string`): CustomerGroupName filters by customer group name.
- `BillingType` (`BillingType`): BillingType filters by payment method.
- `Status` (`PaymentStatus`): Status filters by payment status.
- `Subscription` (`string`): Subscription filters by subscription identifier.
- `Installment` (`string`): Installment filters by installment identifier.
- `ExternalReference` (`string`): ExternalReference filters by caller external reference.
- `PaymentDate` (`Date`): PaymentDate filters by exact payment date.
- `InvoiceStatus` (`InvoiceStatus`): InvoiceStatus filters by fiscal invoice status.
- `EstimatedCreditDate` (`Date`): EstimatedCreditDate filters by exact estimated credit date.
- `PixQrCodeID` (`string`): PixQrCodeID filters by static Pix QR code identifier.
- `Anticipated` (`*bool`): Anticipated filters by whether the payment was anticipated.
- `Anticipable` (`*bool`): Anticipable filters by whether the payment is eligible for anticipation.
- `DateCreatedFrom` (`Date`): DateCreatedFrom filters payments created on or after this date (dateCreated[ge]).
- `DateCreatedTo` (`Date`): DateCreatedTo filters payments created on or before this date (dateCreated[le]).
- `PaymentDateFrom` (`Date`): PaymentDateFrom filters payments paid on or after this date (paymentDate[ge]).
- `PaymentDateTo` (`Date`): PaymentDateTo filters payments paid on or before this date (paymentDate[le]).
- `EstimatedCreditDateFrom` (`Date`): EstimatedCreditDateFrom filters by estimated credit date >= (estimatedCreditDate[ge]).
- `EstimatedCreditDateTo` (`Date`): EstimatedCreditDateTo filters by estimated credit date <= (estimatedCreditDate[le]).
- `DueDateFrom` (`Date`): DueDateFrom filters payments due on or after this date (dueDate[ge]).
- `DueDateTo` (`Date`): DueDateTo filters payments due on or before this date (dueDate[le]).
- `User` (`string`): User filters by the user email that created the charge.
- `CheckoutSession` (`string`): CheckoutSession filters by checkout session identifier.

#### `type PaymentPayWithCard` (struct)

```go
type PaymentPayWithCard struct {
	// CardType selects the card transaction type (required).
	CardType CardTransactionType `json:"cardType"`
	// Card holds raw card details when not using CardToken.
	Card *PaymentCard `json:"card,omitempty"`
	// CardToken pays using a previously tokenized card.
	CardToken *string `json:"cardToken,omitempty"`
}
```

PaymentPayWithCard holds parameters for paying an existing charge via
POST /v3/payments/{id}/payWithCard. Formatting and logging methods redact
sensitive card, token, and holder data.

**Campos:**

- `CardType` (`CardTransactionType`) — tag ``json:"cardType"``: CardType selects the card transaction type (required).
- `Card` (`*PaymentCard`) — tag ``json:"card,omitempty"``: Card holds raw card details when not using CardToken.
- `CardToken` (`*string`) — tag ``json:"cardToken,omitempty"``: CardToken pays using a previously tokenized card.

**Métodos:**

```go
func (PaymentPayWithCard) Format(f fmt.State, _ rune)
```

- **Parâmetros:** `f fmt.State`, `_ rune`

Format redacts sensitive card and token fields for all fmt verbs.

```go
func (PaymentPayWithCard) GoString() string
```

- **Retornos:** `string`

GoString redacts sensitive card and token fields in %#v formatting.

```go
func (PaymentPayWithCard) LogValue() slog.Value
```

- **Retornos:** `slog.Value`

LogValue redacts sensitive card and token fields in slog output.

```go
func (PaymentPayWithCard) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON redacts sensitive card and token fields outside the SDK.

```go
func (PaymentPayWithCard) String() string
```

- **Retornos:** `string`

String redacts sensitive card and token fields.

#### `type PaymentPayWithCreditCard` (struct)

```go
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
```

PaymentPayWithCreditCard holds parameters for paying an existing charge with
a credit card (POST /v3/payments/{id}/payWithCreditCard). Formatting and
logging methods redact all sensitive card, token, and holder data.

**Campos:**

- `CreditCard` (`*CreditCard`) — tag ``json:"creditCard,omitempty"``: CreditCard holds raw credit card details when not using CreditCardToken.
- `CreditCardHolderInfo` (`*CreditCardHolderInfo`) — tag ``json:"creditCardHolderInfo,omitempty"``: CreditCardHolderInfo holds cardholder details when not using CreditCardToken.
- `CreditCardToken` (`*string`) — tag ``json:"creditCardToken,omitempty"``: CreditCardToken pays using a previously tokenized credit card.
- `ThreeDSecure` (`*CreditCardThreeDSecure`) — tag ``json:"threeDSecure,omitempty"``: ThreeDSecure configures 3DS2 challenge callback settings.
- `DeviceInfo` (`*CreditCardDeviceInfo`) — tag ``json:"deviceInfo,omitempty"``: DeviceInfo holds browser telemetry for 3DS2 authentication.

**Métodos:**

```go
func (PaymentPayWithCreditCard) Format(f fmt.State, _ rune)
```

- **Parâmetros:** `f fmt.State`, `_ rune`

Format redacts sensitive card, token, and holder fields for all fmt verbs.

```go
func (PaymentPayWithCreditCard) GoString() string
```

- **Retornos:** `string`

GoString redacts sensitive card, token, and holder fields in %#v formatting.

```go
func (PaymentPayWithCreditCard) LogValue() slog.Value
```

- **Retornos:** `slog.Value`

LogValue redacts sensitive card, token, and holder fields in slog output.

```go
func (PaymentPayWithCreditCard) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON redacts sensitive card, token, and holder fields outside the SDK.

```go
func (PaymentPayWithCreditCard) String() string
```

- **Retornos:** `string`

String redacts sensitive card, token, and holder fields.

#### `type PaymentPixQRCode` (struct)

```go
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
```

PaymentPixQRCode holds the Pix QR code image and copy-paste payload returned
by GET /v3/payments/{id}/pixQrCode.

**Campos:**

- `EncodedImage` (`string`) — tag ``json:"encodedImage"``: EncodedImage is the base64-encoded PNG image of the QR code.
- `Payload` (`string`) — tag ``json:"payload"``: Payload is the Pix copy-and-paste EMV payload string.
- `ExpirationDate` (`string`) — tag ``json:"expirationDate"``: ExpirationDate is the QR code expiration timestamp ("YYYY-MM-DD HH:MM:SS").
- `Description` (`string`) — tag ``json:"description"``: Description is the optional Pix description.

#### `type PaymentReceiveInCash` (struct)

```go
type PaymentReceiveInCash struct {
	// PaymentDate is the date the customer paid (YYYY-MM-DD).
	PaymentDate *Date `json:"paymentDate,omitempty"`
	// Value is the received amount in BRL.
	Value *Money `json:"value,omitempty"`
	// NotifyCustomer sends a payment confirmation notification when true.
	NotifyCustomer *bool `json:"notifyCustomer,omitempty"`
}
```

PaymentReceiveInCash holds parameters for marking a charge as received in
cash outside Asaas (POST /v3/payments/{id}/receiveInCash).

**Campos:**

- `PaymentDate` (`*Date`) — tag ``json:"paymentDate,omitempty"``: PaymentDate is the date the customer paid (YYYY-MM-DD).
- `Value` (`*Money`) — tag ``json:"value,omitempty"``: Value is the received amount in BRL.
- `NotifyCustomer` (`*bool`) — tag ``json:"notifyCustomer,omitempty"``: NotifyCustomer sends a payment confirmation notification when true.

#### `type PaymentRefund` (struct)

```go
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
```

PaymentRefund represents a refund record attached to a payment.

**Campos:**

- `DateCreated` (`string`) — tag ``json:"dateCreated"``: DateCreated is the refund creation timestamp ("YYYY-MM-DD HH:MM:SS").
- `Status` (`RefundStatus`) — tag ``json:"status"``: Status is the refund processing status.
- `Value` (`*Money`) — tag ``json:"value"``: Value is the refunded amount in BRL.
- `EndToEndIdentifier` (`string`) — tag ``json:"endToEndIdentifier"``: EndToEndIdentifier is the Pix end-to-end identifier, when applicable.
- `Description` (`string`) — tag ``json:"description"``: Description is the refund reason or note.
- `EffectiveDate` (`string`) — tag ``json:"effectiveDate"``: EffectiveDate is the timestamp when the refund became effective ("YYYY-MM-DD HH:MM:SS").
- `TransactionReceiptURL` (`string`) — tag ``json:"transactionReceiptUrl"``: TransactionReceiptURL is the URL to the refund receipt, when available.
- `RefundedSplits` (`[]PaymentRefundedSplit`) — tag ``json:"refundedSplits"``: RefundedSplits lists splits reversed by this refund.

#### `type PaymentRefundRequest` (struct)

```go
type PaymentRefundRequest struct {
	// Value is the partial refund amount in BRL. Omit for a full refund.
	Value *Money `json:"value,omitempty"`
	// Description is the reason for the refund.
	Description *string `json:"description,omitempty"`
	// SplitRefunds specifies individual split amounts to reverse.
	SplitRefunds []PaymentRefundSplitRequest `json:"splitRefunds,omitempty"`
}
```

PaymentRefundRequest holds parameters for refunding a payment
(POST /v3/payments/{id}/refund).

**Campos:**

- `Value` (`*Money`) — tag ``json:"value,omitempty"``: Value is the partial refund amount in BRL. Omit for a full refund.
- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description is the reason for the refund.
- `SplitRefunds` (`[]PaymentRefundSplitRequest`) — tag ``json:"splitRefunds,omitempty"``: SplitRefunds specifies individual split amounts to reverse.

#### `type PaymentRefundSplitRequest` (struct)

```go
type PaymentRefundSplitRequest struct {
	// ID is the split identifier (required).
	ID string `json:"id"`
	// Value is the BRL amount to refund from this split (required).
	Value Money `json:"value"`
}
```

PaymentRefundSplitRequest specifies a split amount to reverse during a
payment refund.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the split identifier (required).
- `Value` (`Money`) — tag ``json:"value"``: Value is the BRL amount to refund from this split (required).

#### `type PaymentRefundedSplit` (struct)

```go
type PaymentRefundedSplit struct {
	// ID is the split identifier.
	ID string `json:"id"`
	// Value is the refunded split amount in BRL.
	Value *Money `json:"value"`
	// Done reports whether the split refund completed.
	Done bool `json:"done"`
}
```

PaymentRefundedSplit represents a split entry reversed as part of a refund.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the split identifier.
- `Value` (`*Money`) — tag ``json:"value"``: Value is the refunded split amount in BRL.
- `Done` (`bool`) — tag ``json:"done"``: Done reports whether the split refund completed.

#### `type PaymentSimulateBankSlip` (struct)

```go
type PaymentSimulateBankSlip struct {
	// NetValue is the net amount received in BRL.
	NetValue Money `json:"netValue"`
	// FeeValue is the fixed boleto fee in BRL.
	FeeValue *Money `json:"feeValue"`
	// Installment holds per-parcel simulation values.
	Installment *PaymentSimulateInstallment `json:"installment"`
}
```

PaymentSimulateBankSlip holds bank slip fee simulation results.

**Campos:**

- `NetValue` (`Money`) — tag ``json:"netValue"``: NetValue is the net amount received in BRL.
- `FeeValue` (`*Money`) — tag ``json:"feeValue"``: FeeValue is the fixed boleto fee in BRL.
- `Installment` (`*PaymentSimulateInstallment`) — tag ``json:"installment"``: Installment holds per-parcel simulation values.

#### `type PaymentSimulateCreditCard` (struct)

```go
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
```

PaymentSimulateCreditCard holds credit card fee simulation results.

**Campos:**

- `NetValue` (`Money`) — tag ``json:"netValue"``: NetValue is the net amount received in BRL.
- `FeePercentage` (`*Decimal`) — tag ``json:"feePercentage"``: FeePercentage is the card percentage fee rate.
- `OperationFee` (`*Money`) — tag ``json:"operationFee"``: OperationFee is the fixed per-operation fee in BRL.
- `Installment` (`*PaymentSimulateInstallment`) — tag ``json:"installment"``: Installment holds per-parcel simulation values.

#### `type PaymentSimulateInstallment` (struct)

```go
type PaymentSimulateInstallment struct {
	// PaymentNetValue is the net amount per installment in BRL.
	PaymentNetValue Money `json:"paymentNetValue"`
	// PaymentValue is the gross amount per installment in BRL.
	PaymentValue Money `json:"paymentValue"`
}
```

PaymentSimulateInstallment holds per-installment amounts in a simulation.

**Campos:**

- `PaymentNetValue` (`Money`) — tag ``json:"paymentNetValue"``: PaymentNetValue is the net amount per installment in BRL.
- `PaymentValue` (`Money`) — tag ``json:"paymentValue"``: PaymentValue is the gross amount per installment in BRL.

#### `type PaymentSimulatePix` (struct)

```go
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
```

PaymentSimulatePix holds Pix fee simulation results.

**Campos:**

- `NetValue` (`Money`) — tag ``json:"netValue"``: NetValue is the net amount received in BRL.
- `FeePercentage` (`*Decimal`) — tag ``json:"feePercentage"``: FeePercentage is the Pix percentage fee rate, when applicable.
- `FeeValue` (`*Money`) — tag ``json:"feeValue"``: FeeValue is the fixed Pix fee in BRL, when applicable.
- `Installment` (`*PaymentSimulateInstallment`) — tag ``json:"installment"``: Installment holds per-parcel simulation values.

#### `type PaymentSimulateRequest` (struct)

```go
type PaymentSimulateRequest struct {
	// Value is the total sale amount in BRL (required).
	Value Money `json:"value"`
	// InstallmentCount is the optional number of installments to simulate.
	InstallmentCount *int `json:"installmentCount,omitempty"`
	// BillingTypes lists the payment methods to simulate (required).
	BillingTypes []BillingType `json:"billingTypes"`
}
```

PaymentSimulateRequest holds parameters for simulating net values and fees
(POST /v3/payments/simulate).

**Campos:**

- `Value` (`Money`) — tag ``json:"value"``: Value is the total sale amount in BRL (required).
- `InstallmentCount` (`*int`) — tag ``json:"installmentCount,omitempty"``: InstallmentCount is the optional number of installments to simulate.
- `BillingTypes` (`[]BillingType`) — tag ``json:"billingTypes"``: BillingTypes lists the payment methods to simulate (required).

#### `type PaymentSimulateResponse` (struct)

```go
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
```

PaymentSimulateResponse holds the simulation result returned by
POST /v3/payments/simulate.

**Campos:**

- `Value` (`Money`) — tag ``json:"value"``: Value is the simulated gross amount in BRL.
- `CreditCard` (`*PaymentSimulateCreditCard`) — tag ``json:"creditCard"``: CreditCard holds credit card simulation results, when requested.
- `BankSlip` (`*PaymentSimulateBankSlip`) — tag ``json:"bankSlip"``: BankSlip holds bank slip simulation results, when requested.
- `Pix` (`*PaymentSimulatePix`) — tag ``json:"pix"``: Pix holds Pix simulation results, when requested.

#### `type PaymentSplit` (struct)

```go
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
```

PaymentSplit represents a split configuration returned inside a [Payment].

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the unique split identifier.
- `WalletID` (`string`) — tag ``json:"walletId"``: WalletID is the destination Asaas wallet identifier.
- `FixedValue` (`*Money`) — tag ``json:"fixedValue"``: FixedValue is the fixed split amount in BRL, when configured.
- `PercentualValue` (`*Decimal`) — tag ``json:"percentualValue"``: PercentualValue is the percentage split rate, when configured.
- `TotalValue` (`*Money`) — tag ``json:"totalValue"``: TotalValue is the effective split value in BRL.
- `CancellationReason` (`SplitCancellationReason`) — tag ``json:"cancellationReason"``: CancellationReason explains why the split was canceled, if applicable.
- `Status` (`SplitStatus`) — tag ``json:"status"``: Status is the current split status.
- `ExternalReference` (`string`) — tag ``json:"externalReference"``: ExternalReference is the caller's external identifier for the split.
- `Description` (`string`) — tag ``json:"description"``: Description is a free-form note about the split.

#### `type PaymentSplitRecord` (struct)

```go
type PaymentSplitRecord struct {
	// ID is the unique split identifier.
	ID string `json:"id"`
	// WalletID is the destination wallet identifier.
	WalletID string `json:"walletId"`
	// OriginAccountID is the Asaas account identifier that originated the split.
	OriginAccountID string `json:"originAccountId"`
	// DestinationAccountID is the Asaas account identifier that receives the split.
	DestinationAccountID string `json:"destinationAccountId"`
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
	// CreditDate is the date the split value is credited (YYYY-MM-DD).
	CreditDate Date `json:"creditDate"`
	// Payment holds summary details of the associated payment.
	Payment *SplitPaymentInfo `json:"payment"`
}
```

PaymentSplitRecord represents a paid or received split returned by
/v3/payments/splits/paid and /v3/payments/splits/received.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the unique split identifier.
- `WalletID` (`string`) — tag ``json:"walletId"``: WalletID is the destination wallet identifier.
- `OriginAccountID` (`string`) — tag ``json:"originAccountId"``: OriginAccountID is the Asaas account identifier that originated the split.
- `DestinationAccountID` (`string`) — tag ``json:"destinationAccountId"``: DestinationAccountID is the Asaas account identifier that receives the split.
- `FixedValue` (`*Money`) — tag ``json:"fixedValue"``: FixedValue is the fixed split amount in BRL, when configured.
- `PercentualValue` (`*Decimal`) — tag ``json:"percentualValue"``: PercentualValue is the percentage split rate, when configured.
- `TotalValue` (`*Money`) — tag ``json:"totalValue"``: TotalValue is the effective split value in BRL.
- `CancellationReason` (`SplitCancellationReason`) — tag ``json:"cancellationReason"``: CancellationReason explains why the split was canceled, if applicable.
- `Status` (`SplitStatus`) — tag ``json:"status"``: Status is the current split status.
- `ExternalReference` (`string`) — tag ``json:"externalReference"``: ExternalReference is the caller's external identifier for the split.
- `Description` (`string`) — tag ``json:"description"``: Description is a free-form note about the split.
- `CreditDate` (`Date`) — tag ``json:"creditDate"``: CreditDate is the date the split value is credited (YYYY-MM-DD).
- `Payment` (`*SplitPaymentInfo`) — tag ``json:"payment"``: Payment holds summary details of the associated payment.

#### `type PaymentSplitRequest` (struct)

```go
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
```

PaymentSplitRequest configures a split rule when creating or updating a
payment.

**Campos:**

- `WalletID` (`string`) — tag ``json:"walletId"``: WalletID is the destination Asaas wallet identifier (required).
- `FixedValue` (`*Money`) — tag ``json:"fixedValue,omitempty"``: FixedValue sets a fixed BRL amount per charge.
- `PercentualValue` (`*Decimal`) — tag ``json:"percentualValue,omitempty"``: PercentualValue sets a percentage of the net charge value.
- `TotalFixedValue` (`*Money`) — tag ``json:"totalFixedValue,omitempty"``: TotalFixedValue sets a total fixed BRL amount across installments.
- `ExternalReference` (`*string`) — tag ``json:"externalReference,omitempty"``: ExternalReference is the caller's external identifier for the split.
- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description is a free-form note about the split.

#### `type PaymentStatistics` (struct)

```go
type PaymentStatistics struct {
	// Quantity is the number of matching charges.
	Quantity int `json:"quantity"`
	// Value is the gross sum of matching charges in BRL.
	Value Money `json:"value"`
	// NetValue is the net sum of matching charges in BRL.
	NetValue Money `json:"netValue"`
}
```

PaymentStatistics holds aggregated charge statistics returned by
GET /v3/finance/payment/statistics.

**Campos:**

- `Quantity` (`int`) — tag ``json:"quantity"``: Quantity is the number of matching charges.
- `Value` (`Money`) — tag ``json:"value"``: Value is the gross sum of matching charges in BRL.
- `NetValue` (`Money`) — tag ``json:"netValue"``: NetValue is the net sum of matching charges in BRL.

#### `type PaymentStatisticsOptions` (struct)

```go
type PaymentStatisticsOptions struct {
	// Customer filters by customer identifier.
	Customer string
	// BillingType filters by payment method.
	BillingType BillingType
	// Status filters by payment status.
	Status PaymentStatus
	// Anticipated filters by whether charges were anticipated.
	Anticipated *bool
	// DateCreatedFrom filters by dateCreated[ge].
	DateCreatedFrom Date
	// DateCreatedTo filters by dateCreated[le].
	DateCreatedTo Date
	// DueDateFrom filters by dueDate[ge].
	DueDateFrom Date
	// DueDateTo filters by dueDate[le].
	DueDateTo Date
	// EstimatedCreditDateFrom filters by estimatedCreditDate[ge].
	EstimatedCreditDateFrom Date
	// EstimatedCreditDateTo filters by estimatedCreditDate[le].
	EstimatedCreditDateTo Date
	// ExternalReference filters by caller external reference.
	ExternalReference string
}
```

PaymentStatisticsOptions configures filters for
GET /v3/finance/payment/statistics.

**Campos:**

- `Customer` (`string`): Customer filters by customer identifier.
- `BillingType` (`BillingType`): BillingType filters by payment method.
- `Status` (`PaymentStatus`): Status filters by payment status.
- `Anticipated` (`*bool`): Anticipated filters by whether charges were anticipated.
- `DateCreatedFrom` (`Date`): DateCreatedFrom filters by dateCreated[ge].
- `DateCreatedTo` (`Date`): DateCreatedTo filters by dateCreated[le].
- `DueDateFrom` (`Date`): DueDateFrom filters by dueDate[ge].
- `DueDateTo` (`Date`): DueDateTo filters by dueDate[le].
- `EstimatedCreditDateFrom` (`Date`): EstimatedCreditDateFrom filters by estimatedCreditDate[ge].
- `EstimatedCreditDateTo` (`Date`): EstimatedCreditDateTo filters by estimatedCreditDate[le].
- `ExternalReference` (`string`): ExternalReference filters by caller external reference.

#### `type PaymentStatus` (named)

```go
type PaymentStatus string
```

PaymentStatus identifies the lifecycle state of an Asaas payment.
It is a typed string so new statuses returned by the API decode without error.

#### `type PaymentStatusResult` (struct)

```go
type PaymentStatusResult struct {
	// Status is the current lifecycle state of the payment.
	Status PaymentStatus `json:"status"`
}
```

PaymentStatusResult holds the status returned by GET /v3/payments/{id}/status.

**Campos:**

- `Status` (`PaymentStatus`) — tag ``json:"status"``: Status is the current lifecycle state of the payment.

#### `type PaymentUpdate` (struct)

```go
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
```

PaymentUpdate holds the parameters for modifying an existing [Payment]
(PUT /v3/payments/{id} and PUT /v3/lean/payments/{id}).

**Campos:**

- `BillingType` (`BillingType`) — tag ``json:"billingType"``: BillingType updates the payment method (required by the API).
- `Value` (`Money`) — tag ``json:"value"``: Value updates the charge amount in BRL (required by the API).
- `DueDate` (`Date`) — tag ``json:"dueDate"``: DueDate updates the charge due date in YYYY-MM-DD (required by the API).
- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description replaces the charge description when non-nil.
- `DaysAfterDueDateToRegistrationCancellation` (`*int`) — tag ``json:"daysAfterDueDateToRegistrationCancellation,omitempty"``: DaysAfterDueDateToRegistrationCancellation updates boleto cancellation days when non-nil.
- `ExternalReference` (`*string`) — tag ``json:"externalReference,omitempty"``: ExternalReference replaces the external reference when non-nil.
- `Discount` (`*PaymentDiscount`) — tag ``json:"discount,omitempty"``: Discount updates discount rules when non-nil.
- `Interest` (`*PaymentInterest`) — tag ``json:"interest,omitempty"``: Interest updates monthly interest when non-nil.
- `Fine` (`*PaymentFine`) — tag ``json:"fine,omitempty"``: Fine updates late-payment fine when non-nil.
- `PostalService` (`*bool`) — tag ``json:"postalService,omitempty"``: PostalService updates postal service mailing when non-nil.
- `Split` (`[]PaymentSplitRequest`) — tag ``json:"split,omitempty"``: Split replaces payment split rules when non-nil.
- `Callback` (`*PaymentCallback`) — tag ``json:"callback,omitempty"``: Callback updates post-payment redirect settings when non-nil.

#### `type PaymentViewingInfo` (struct)

```go
type PaymentViewingInfo struct {
	// InvoiceViewedDate is when the customer viewed the invoice ("YYYY-MM-DD HH:MM:SS").
	InvoiceViewedDate string `json:"invoiceViewedDate"`
	// BoletoViewedDate is when the customer viewed the bank slip ("YYYY-MM-DD HH:MM:SS").
	BoletoViewedDate string `json:"boletoViewedDate"`
}
```

PaymentViewingInfo holds customer viewing timestamps returned by
GET /v3/payments/{id}/viewingInfo.

**Campos:**

- `InvoiceViewedDate` (`string`) — tag ``json:"invoiceViewedDate"``: InvoiceViewedDate is when the customer viewed the invoice ("YYYY-MM-DD HH:MM:SS").
- `BoletoViewedDate` (`string`) — tag ``json:"boletoViewedDate"``: BoletoViewedDate is when the customer viewed the bank slip ("YYYY-MM-DD HH:MM:SS").

#### `type PaymentsService` (struct)

```go
type PaymentsService struct {
	// Lean provides operations on payments returning summarized payloads
	// (/v3/lean/payments).
	Lean *LeanPaymentsService

	// client is the parent [Client] used to execute HTTP requests.
	client *Client
}
```

PaymentsService provides operations on Asaas payments, lean payments,
payment documents, refunds, and splits. It is safe for concurrent use.

**Campos:**

- `Lean` (`*LeanPaymentsService`): Lean provides operations on payments returning summarized payloads

**Métodos:**

```go
func (s *PaymentsService) All(ctx context.Context, opts PaymentListOptions) iter.Seq2[Payment, error]
```

- **Parâmetros:** `ctx context.Context`, `opts PaymentListOptions`
- **Retornos:** `iter.Seq2[Payment, error]`

All returns a lazy [iter.Seq2] iterator over all [Payment] resources
matching opts.

```go
func (s *PaymentsService) AllPaidSplits(ctx context.Context, opts SplitListOptions) iter.Seq2[PaymentSplitRecord, error]
```

- **Parâmetros:** `ctx context.Context`, `opts SplitListOptions`
- **Retornos:** `iter.Seq2[PaymentSplitRecord, error]`

AllPaidSplits returns a lazy [iter.Seq2] iterator over all paid splits
matching opts.

```go
func (s *PaymentsService) AllReceivedSplits(ctx context.Context, opts SplitListOptions) iter.Seq2[PaymentSplitRecord, error]
```

- **Parâmetros:** `ctx context.Context`, `opts SplitListOptions`
- **Retornos:** `iter.Seq2[PaymentSplitRecord, error]`

AllReceivedSplits returns a lazy [iter.Seq2] iterator over all received
splits matching opts.

```go
func (s *PaymentsService) BillingInfo(ctx context.Context, id string) (PaymentBillingInfo, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `PaymentBillingInfo`, `*Response`, `error`

BillingInfo retrieves payment method billing details for a payment
(GET /v3/payments/{id}/billingInfo).

```go
func (s *PaymentsService) CaptureAuthorized(ctx context.Context, id string) (Payment, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `Payment`, `*Response`, `error`

CaptureAuthorized captures a previously pre-authorized credit card charge
(POST /v3/payments/{id}/captureAuthorizedPayment). It is never retried
automatically.

```go
func (s *PaymentsService) Create(ctx context.Context, in PaymentCreate) (Payment, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in PaymentCreate`
- **Retornos:** `Payment`, `*Response`, `error`

Create creates a new [Payment] (POST /v3/payments). Create is never retried
automatically.

```go
func (s *PaymentsService) CreateWithCreditCard(ctx context.Context, in PaymentCreateWithCreditCard) (Payment, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in PaymentCreateWithCreditCard`
- **Retornos:** `Payment`, `*Response`, `error`

CreateWithCreditCard creates and immediately processes a credit card
[Payment] (POST /v3/payments/). CreateWithCreditCard is never retried
automatically.

```go
func (s *PaymentsService) Delete(ctx context.Context, id string) (PaymentDeleteResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `PaymentDeleteResult`, `*Response`, `error`

Delete removes an existing [Payment] by id (DELETE /v3/payments/{id}).
Delete is never retried automatically.

```go
func (s *PaymentsService) DeleteDocument(ctx context.Context, id, documentID string) (PaymentDocumentDeleteResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `documentID string`
- **Retornos:** `PaymentDocumentDeleteResult`, `*Response`, `error`

DeleteDocument removes a document attached to payment id
(DELETE /v3/payments/{id}/documents/{documentId}). It is never retried
automatically.

```go
func (s *PaymentsService) Get(ctx context.Context, id string) (Payment, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `Payment`, `*Response`, `error`

Get retrieves a single [Payment] by id (GET /v3/payments/{id}).

```go
func (s *PaymentsService) GetDocument(ctx context.Context, id, documentID string) (PaymentDocument, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `documentID string`
- **Retornos:** `PaymentDocument`, `*Response`, `error`

GetDocument retrieves a single document attached to payment id
(GET /v3/payments/{id}/documents/{documentId}).

```go
func (s *PaymentsService) GetPaidSplit(ctx context.Context, id string) (PaymentSplitRecord, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `PaymentSplitRecord`, `*Response`, `error`

GetPaidSplit retrieves a single paid split by id
(GET /v3/payments/splits/paid/{id}).

```go
func (s *PaymentsService) GetReceivedSplit(ctx context.Context, id string) (PaymentSplitRecord, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `PaymentSplitRecord`, `*Response`, `error`

GetReceivedSplit retrieves a single received split by id
(GET /v3/payments/splits/received/{id}).

```go
func (s *PaymentsService) IdentificationField(ctx context.Context, id string) (PaymentIdentificationField, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `PaymentIdentificationField`, `*Response`, `error`

IdentificationField retrieves the bank slip digitable line and barcode for a
payment (GET /v3/payments/{id}/identificationField).

```go
func (s *PaymentsService) Limits(ctx context.Context) (PaymentLimits, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `PaymentLimits`, `*Response`, `error`

Limits retrieves the account's charge creation limits
(GET /v3/payments/limits).

```go
func (s *PaymentsService) List(ctx context.Context, opts PaymentListOptions) (Page[Payment], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts PaymentListOptions`
- **Retornos:** `Page[Payment]`, `*Response`, `error`

List retrieves a single [Page] of [Payment] resources matching opts
(GET /v3/payments).

```go
func (s *PaymentsService) ListContractualEffectRestrictions(ctx context.Context, id string, opts ListOptions) (Page[ContractualEffectRestriction], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `opts ListOptions`
- **Retornos:** `Page[ContractualEffectRestriction]`, `*Response`, `error`

ListContractualEffectRestrictions lists receivable registration restrictions
blocking anticipation of payment id
(GET /v3/payments/{id}/contractualEffectRestrictions).

```go
func (s *PaymentsService) ListDocuments(ctx context.Context, id string) (Page[PaymentDocument], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `Page[PaymentDocument]`, `*Response`, `error`

ListDocuments retrieves all documents attached to payment id
(GET /v3/payments/{id}/documents).

```go
func (s *PaymentsService) ListPaidSplits(ctx context.Context, opts SplitListOptions) (Page[PaymentSplitRecord], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts SplitListOptions`
- **Retornos:** `Page[PaymentSplitRecord]`, `*Response`, `error`

ListPaidSplits retrieves a [Page] of splits paid by the account
(GET /v3/payments/splits/paid).

```go
func (s *PaymentsService) ListReceivedSplits(ctx context.Context, opts SplitListOptions) (Page[PaymentSplitRecord], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts SplitListOptions`
- **Retornos:** `Page[PaymentSplitRecord]`, `*Response`, `error`

ListReceivedSplits retrieves a [Page] of splits received by the account
(GET /v3/payments/splits/received).

```go
func (s *PaymentsService) ListRefunds(ctx context.Context, id string) (Page[PaymentRefund], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `Page[PaymentRefund]`, `*Response`, `error`

ListRefunds lists all refunds performed on payment id
(GET /v3/payments/{id}/refunds).

```go
func (s *PaymentsService) PayWithCard(ctx context.Context, id string, in PaymentPayWithCard) (Payment, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `in PaymentPayWithCard`
- **Retornos:** `Payment`, `*Response`, `error`

PayWithCard pays an existing charge using a credit or voucher card
(POST /v3/payments/{id}/payWithCard). It is never retried automatically.

```go
func (s *PaymentsService) PayWithCreditCard(ctx context.Context, id string, in PaymentPayWithCreditCard) (Payment, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `in PaymentPayWithCreditCard`
- **Retornos:** `Payment`, `*Response`, `error`

PayWithCreditCard pays an existing charge with a credit card
(POST /v3/payments/{id}/payWithCreditCard). It is never retried
automatically.

```go
func (s *PaymentsService) PixQRCode(ctx context.Context, id string) (PaymentPixQRCode, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `PaymentPixQRCode`, `*Response`, `error`

PixQRCode retrieves the Pix QR code image and copy-paste payload for a
payment (GET /v3/payments/{id}/pixQrCode).

```go
func (s *PaymentsService) ReceiveInCash(ctx context.Context, id string, in PaymentReceiveInCash) (Payment, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `in PaymentReceiveInCash`
- **Retornos:** `Payment`, `*Response`, `error`

ReceiveInCash marks an unpaid charge as received in cash outside Asaas
(POST /v3/payments/{id}/receiveInCash). It is never retried automatically.

```go
func (s *PaymentsService) Refund(ctx context.Context, id string, in PaymentRefundRequest) (Payment, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `in PaymentRefundRequest`
- **Retornos:** `Payment`, `*Response`, `error`

Refund refunds a received or confirmed payment, in full or partially
(POST /v3/payments/{id}/refund). It is never retried automatically.

```go
func (s *PaymentsService) RefundBankSlip(ctx context.Context, id string) (PaymentBankSlipRefundResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `PaymentBankSlipRefundResult`, `*Response`, `error`

RefundBankSlip initiates a bank slip refund and returns the URL for the
customer to provide bank account details
(POST /v3/payments/{id}/bankSlip/refund). It is never retried automatically.

```go
func (s *PaymentsService) Restore(ctx context.Context, id string) (Payment, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `Payment`, `*Response`, `error`

Restore restores a previously removed [Payment] by id
(POST /v3/payments/{id}/restore). Restore is never retried automatically.

```go
func (s *PaymentsService) Simulate(ctx context.Context, in PaymentSimulateRequest) (PaymentSimulateResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in PaymentSimulateRequest`
- **Retornos:** `PaymentSimulateResponse`, `*Response`, `error`

Simulate calculates fees and net amounts for a sale
(POST /v3/payments/simulate). Simulate is never retried automatically.

```go
func (s *PaymentsService) Status(ctx context.Context, id string) (PaymentStatusResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `PaymentStatusResult`, `*Response`, `error`

Status retrieves the current status of a payment
(GET /v3/payments/{id}/status).

```go
func (s *PaymentsService) UndoReceivedInCash(ctx context.Context, id string) (Payment, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `Payment`, `*Response`, `error`

UndoReceivedInCash reverts a cash-receipt confirmation on a payment
(POST /v3/payments/{id}/undoReceivedInCash). It is never retried
automatically.

```go
func (s *PaymentsService) Update(ctx context.Context, id string, in PaymentUpdate) (Payment, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `in PaymentUpdate`
- **Retornos:** `Payment`, `*Response`, `error`

Update modifies an existing [Payment] by id (PUT /v3/payments/{id}). Update
is never retried automatically.

```go
func (s *PaymentsService) UpdateDocument(ctx context.Context, id, documentID string, in PaymentDocumentUpdate) (PaymentDocument, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `documentID string`, `in PaymentDocumentUpdate`
- **Retornos:** `PaymentDocument`, `*Response`, `error`

UpdateDocument updates metadata settings on a payment document
(PUT /v3/payments/{id}/documents/{documentId}). It is never retried
automatically.

```go
func (s *PaymentsService) UploadDocument(ctx context.Context, id string, in PaymentDocumentUpload) (PaymentDocument, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `in PaymentDocumentUpload`
- **Retornos:** `PaymentDocument`, `*Response`, `error`

UploadDocument streams a document file as multipart/form-data and attaches
it to payment id (POST /v3/payments/{id}/documents). It is never retried
automatically.

```go
func (s *PaymentsService) ViewingInfo(ctx context.Context, id string) (PaymentViewingInfo, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `PaymentViewingInfo`, `*Response`, `error`

ViewingInfo retrieves invoice and bank slip viewing timestamps for a payment
(GET /v3/payments/{id}/viewingInfo).

#### `type PersonType` (named)

```go
type PersonType string
```

PersonType identifies whether an Asaas customer is an individual or a
company. It is a typed string so new values returned by the API decode
without error.

#### `type PixAddressKey` (struct)

```go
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
```

PixAddressKey represents a Pix address key registered in the Asaas account.
Formatting, logging, and public JSON marshaling redact the Pix key value.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the unique Pix key identifier.
- `Key` (`string`) — tag ``json:"key"``: Key is the actual Pix key string.
- `Type` (`PixKeyType`) — tag ``json:"type"``: Type is the Pix key type (EVP, CPF, CNPJ, EMAIL, PHONE).
- `Status` (`PixKeyStatus`) — tag ``json:"status"``: Status is the current key lifecycle status.
- `DateCreated` (`string`) — tag ``json:"dateCreated"``: DateCreated is the creation timestamp ("YYYY-MM-DD HH:MM:SS").
- `CanBeDeleted` (`bool`) — tag ``json:"canBeDeleted"``: CanBeDeleted reports whether the key can be removed.
- `CannotBeDeletedReason` (`string`) — tag ``json:"cannotBeDeletedReason"``: CannotBeDeletedReason explains why the key cannot be removed, if any.
- `QRCode` (`*PixKeyQRCode`) — tag ``json:"qrCode"``: QRCode holds the key's QR code image and payload.

**Métodos:**

```go
func (PixAddressKey) Format(f fmt.State, _ rune)
```

- **Parâmetros:** `f fmt.State`, `_ rune`

Format redacts the Pix key for all fmt verbs.

```go
func (PixAddressKey) GoString() string
```

- **Retornos:** `string`

GoString redacts the Pix key in %#v formatting.

```go
func (PixAddressKey) LogValue() slog.Value
```

- **Retornos:** `slog.Value`

LogValue redacts the Pix key in slog output.

```go
func (PixAddressKey) String() string
```

- **Retornos:** `string`

String redacts the Pix key.

#### `type PixAddressKeyCreate` (struct)

```go
type PixAddressKeyCreate struct {
	// Type is the Pix key type to create (required, typically [PixKeyTypeEVP]).
	Type PixKeyType `json:"type"`
}
```

PixAddressKeyCreate holds parameters for creating a Pix key
(POST /v3/pix/addressKeys).

**Campos:**

- `Type` (`PixKeyType`) — tag ``json:"type"``: Type is the Pix key type to create (required, typically [PixKeyTypeEVP]).

#### `type PixAddressKeyListOptions` (struct)

```go
type PixAddressKeyListOptions struct {
	// ListOptions holds pagination parameters.
	ListOptions
	// Status filters by a single key status.
	Status PixKeyStatus
	// StatusList filters by a comma-separated list of statuses.
	StatusList string
}
```

PixAddressKeyListOptions configures pagination and filters for listing Pix
keys (GET /v3/pix/addressKeys).

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions holds pagination parameters.
- `Status` (`PixKeyStatus`): Status filters by a single key status.
- `StatusList` (`string`): StatusList filters by a comma-separated list of statuses.

#### `type PixAutomaticAuthorization` (struct)

```go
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
```

PixAutomaticAuthorization represents a Pix Automático authorization.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the unique authorization identifier.
- `EndToEndIdentifier` (`string`) — tag ``json:"endToEndIdentifier"``: EndToEndIdentifier is the Bacen E2E identifier.
- `Status` (`string`) — tag ``json:"status"``: Status is the authorization status.
- `CustomerID` (`string`) — tag ``json:"customerId"``: CustomerID is the customer identifier.
- `SubscriptionID` (`string`) — tag ``json:"subscriptionId"``: SubscriptionID is the linked subscription identifier, if any.
- `ContractID` (`string`) — tag ``json:"contractId"``: ContractID is the contract identifier.
- `Frequency` (`string`) — tag ``json:"frequency"``: Frequency is the recurrence frequency.
- `OriginType` (`string`) — tag ``json:"originType"``: OriginType is the authorization origin.
- `PaymentCreationMode` (`string`) — tag ``json:"paymentCreationMode"``: PaymentCreationMode is the payment creation mode.
- `RetryPolicy` (`string`) — tag ``json:"retryPolicy"``: RetryPolicy is the retry policy.
- `StartDate` (`Date`) — tag ``json:"startDate"``: StartDate is the start date (YYYY-MM-DD).
- `FinishDate` (`Date`) — tag ``json:"finishDate"``: FinishDate is the optional finish date (YYYY-MM-DD).
- `Value` (`*Money`) — tag ``json:"value"``: Value is the recurring amount in BRL.
- `MinLimitValue` (`*Money`) — tag ``json:"minLimitValue"``: MinLimitValue is the minimum limit amount in BRL.
- `Description` (`string`) — tag ``json:"description"``: Description is the authorization description.
- `CancellationDate` (`Date`) — tag ``json:"cancellationDate"``: CancellationDate is the cancellation date (YYYY-MM-DD).
- `CancellationReason` (`string`) — tag ``json:"cancellationReason"``: CancellationReason explains why it was canceled.
- `Payload` (`string`) — tag ``json:"payload"``: Payload is the QR code payload.
- `EncodedImage` (`string`) — tag ``json:"encodedImage"``: EncodedImage is the base64-encoded QR code PNG.
- `ImmediateQRCode` (`*PixAutomaticImmediateQRCodeResponse`) — tag ``json:"immediateQrCode"``: ImmediateQRCode holds immediate QR code metadata.

#### `type PixAutomaticAuthorizationCreate` (struct)

```go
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
```

PixAutomaticAuthorizationCreate holds parameters for creating a Pix
Automático authorization (POST /v3/pix/automatic/authorizations). Formatting,
logging, and public JSON marshaling redact embedded Pix keys.

**Campos:**

- `Frequency` (`string`) — tag ``json:"frequency"``: Frequency is the billing frequency (required).
- `ContractID` (`string`) — tag ``json:"contractId"``: ContractID is the contract identifier (required).
- `StartDate` (`Date`) — tag ``json:"startDate"``: StartDate is the start date (YYYY-MM-DD) (required).
- `FinishDate` (`*Date`) — tag ``json:"finishDate,omitempty"``: FinishDate is the optional finish date (YYYY-MM-DD).
- `Value` (`*Money`) — tag ``json:"value,omitempty"``: Value is the fixed recurring value in BRL.
- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description is the authorization description.
- `CustomerID` (`string`) — tag ``json:"customerId"``: CustomerID is the Asaas customer identifier (required).
- `ImmediateQRCode` (`PixAutomaticImmediateQRCodeRequest`) — tag ``json:"immediateQrCode"``: ImmediateQRCode configures the initial payment QR code (required).
- `MinLimitValue` (`*Money`) — tag ``json:"minLimitValue,omitempty"``: MinLimitValue sets the minimum limit value in BRL.
- `PaymentCreationMode` (`*string`) — tag ``json:"paymentCreationMode,omitempty"``: PaymentCreationMode configures payment creation behavior.
- `RetryPolicy` (`*string`) — tag ``json:"retryPolicy,omitempty"``: RetryPolicy configures retry behavior.

**Métodos:**

```go
func (PixAutomaticAuthorizationCreate) Format(f fmt.State, _ rune)
```

- **Parâmetros:** `f fmt.State`, `_ rune`

Format redacts embedded Pix keys for all fmt verbs.

```go
func (PixAutomaticAuthorizationCreate) GoString() string
```

- **Retornos:** `string`

GoString redacts embedded Pix keys in %#v formatting.

```go
func (PixAutomaticAuthorizationCreate) LogValue() slog.Value
```

- **Retornos:** `slog.Value`

LogValue redacts embedded Pix keys in slog output.

```go
func (PixAutomaticAuthorizationCreate) String() string
```

- **Retornos:** `string`

String redacts embedded Pix keys.

#### `type PixAutomaticAuthorizationListOptions` (struct)

```go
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
```

PixAutomaticAuthorizationListOptions configures pagination and filters for
GET /v3/pix/automatic/authorizations.

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions holds pagination parameters.
- `Status` (`string`): Status filters by authorization status.
- `CustomerID` (`string`): CustomerID filters by customer identifier.
- `SubscriptionID` (`string`): SubscriptionID filters by subscription identifier.

#### `type PixAutomaticImmediateQRCodeRequest` (struct)

```go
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
```

PixAutomaticImmediateQRCodeRequest configures the initial QR code inside
[PixAutomaticAuthorizationCreate]. Formatting, logging, and public JSON
marshaling redact the Pix key.

**Campos:**

- `ExpirationSeconds` (`int`) — tag ``json:"expirationSeconds"``: ExpirationSeconds sets the QR code TTL in seconds (required).
- `OriginalValue` (`Money`) — tag ``json:"originalValue"``: OriginalValue is the initial charge amount in BRL (required).
- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description is the optional description.
- `PixKey` (`*string`) — tag ``json:"pixKey,omitempty"``: PixKey is the receiving Pix key.

**Métodos:**

```go
func (PixAutomaticImmediateQRCodeRequest) Format(f fmt.State, _ rune)
```

- **Parâmetros:** `f fmt.State`, `_ rune`

Format redacts the Pix key for all fmt verbs.

```go
func (PixAutomaticImmediateQRCodeRequest) GoString() string
```

- **Retornos:** `string`

GoString redacts the Pix key in %#v formatting.

```go
func (PixAutomaticImmediateQRCodeRequest) LogValue() slog.Value
```

- **Retornos:** `slog.Value`

LogValue redacts the Pix key in slog output.

```go
func (PixAutomaticImmediateQRCodeRequest) String() string
```

- **Retornos:** `string`

String redacts the Pix key.

#### `type PixAutomaticImmediateQRCodeResponse` (struct)

```go
type PixAutomaticImmediateQRCodeResponse struct {
	// ConciliationIdentifier is the txid.
	ConciliationIdentifier string `json:"conciliationIdentifier"`
	// ExpirationDate is the expiration timestamp.
	ExpirationDate string `json:"expirationDate"`
}
```

PixAutomaticImmediateQRCodeResponse holds metadata about the immediate QR
code returned on a [PixAutomaticAuthorization].

**Campos:**

- `ConciliationIdentifier` (`string`) — tag ``json:"conciliationIdentifier"``: ConciliationIdentifier is the txid.
- `ExpirationDate` (`string`) — tag ``json:"expirationDate"``: ExpirationDate is the expiration timestamp.

#### `type PixAutomaticInstructionAuth` (struct)

```go
type PixAutomaticInstructionAuth struct {
	// ID is the authorization identifier.
	ID string `json:"id"`
	// CustomerID is the customer identifier.
	CustomerID string `json:"customerId"`
	// EndToEndIdentifier is the E2E identifier.
	EndToEndIdentifier string `json:"endToEndIdentifier"`
}
```

PixAutomaticInstructionAuth summarizes the parent authorization on a payment
instruction.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the authorization identifier.
- `CustomerID` (`string`) — tag ``json:"customerId"``: CustomerID is the customer identifier.
- `EndToEndIdentifier` (`string`) — tag ``json:"endToEndIdentifier"``: EndToEndIdentifier is the E2E identifier.

#### `type PixAutomaticInstructionListOptions` (struct)

```go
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
```

PixAutomaticInstructionListOptions configures filters for
GET /v3/pix/automatic/paymentInstructions.

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions holds pagination parameters.
- `AuthorizationID` (`string`): AuthorizationID filters by authorization identifier.
- `CustomerID` (`string`): CustomerID filters by customer identifier.
- `PaymentID` (`string`): PaymentID filters by payment identifier.
- `Status` (`string`): Status filters by instruction status.

#### `type PixAutomaticInstructionRetryRequest` (struct)

```go
type PixAutomaticInstructionRetryRequest struct {
	// DueDate is the new retry due date (YYYY-MM-DD) (required).
	DueDate Date `json:"dueDate"`
}
```

PixAutomaticInstructionRetryRequest schedules a retry for a Pix Automático
payment instruction (POST /v3/pix/automatic/paymentInstructions/{id}/retries).

**Campos:**

- `DueDate` (`Date`) — tag ``json:"dueDate"``: DueDate is the new retry due date (YYYY-MM-DD) (required).

#### `type PixAutomaticPaymentInstruction` (struct)

```go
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
```

PixAutomaticPaymentInstruction represents a Pix Automático payment
instruction.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the unique instruction identifier.
- `EndToEndIdentifier` (`string`) — tag ``json:"endToEndIdentifier"``: EndToEndIdentifier is the Bacen E2E identifier.
- `DueDate` (`Date`) — tag ``json:"dueDate"``: DueDate is the due date (YYYY-MM-DD).
- `Status` (`string`) — tag ``json:"status"``: Status is the instruction status.
- `Purpose` (`string`) — tag ``json:"purpose"``: Purpose is the instruction purpose.
- `PaymentID` (`string`) — tag ``json:"paymentId"``: PaymentID is the linked payment identifier.
- `RefusalReason` (`string`) — tag ``json:"refusalReason"``: RefusalReason explains why the instruction was refused.
- `RetryAttempt` (`*int`) — tag ``json:"retryAttempt"``: RetryAttempt is the retry counter.
- `Authorization` (`*PixAutomaticInstructionAuth`) — tag ``json:"authorization"``: Authorization summarizes the parent authorization.

#### `type PixAutomaticService` (struct)

```go
type PixAutomaticService struct {
	// client is the parent [Client] used to execute HTTP requests.
	client *Client
}
```

PixAutomaticService provides Pix Automático authorization and payment
instruction operations (/v3/pix/automatic). It is safe for concurrent use.

**Métodos:**

```go
func (s *PixAutomaticService) AllAuthorizations(ctx context.Context, opts PixAutomaticAuthorizationListOptions) iter.Seq2[PixAutomaticAuthorization, error]
```

- **Parâmetros:** `ctx context.Context`, `opts PixAutomaticAuthorizationListOptions`
- **Retornos:** `iter.Seq2[PixAutomaticAuthorization, error]`

AllAuthorizations returns a lazy [iter.Seq2] iterator over all Pix Automático
authorizations matching opts.

```go
func (s *PixAutomaticService) AllPaymentInstructions(ctx context.Context, opts PixAutomaticInstructionListOptions) iter.Seq2[PixAutomaticPaymentInstruction, error]
```

- **Parâmetros:** `ctx context.Context`, `opts PixAutomaticInstructionListOptions`
- **Retornos:** `iter.Seq2[PixAutomaticPaymentInstruction, error]`

AllPaymentInstructions returns a lazy [iter.Seq2] iterator over all Pix
Automático payment instructions matching opts.

```go
func (s *PixAutomaticService) CancelAuthorization(ctx context.Context, id string) (PixAutomaticAuthorization, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `PixAutomaticAuthorization`, `*Response`, `error`

CancelAuthorization cancels a Pix Automático authorization
(DELETE /v3/pix/automatic/authorizations/{id}). It is never retried
automatically.

```go
func (s *PixAutomaticService) CreateAuthorization(ctx context.Context, in PixAutomaticAuthorizationCreate) (PixAutomaticAuthorization, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in PixAutomaticAuthorizationCreate`
- **Retornos:** `PixAutomaticAuthorization`, `*Response`, `error`

CreateAuthorization creates a Pix Automático authorization
(POST /v3/pix/automatic/authorizations). It is never retried automatically.

```go
func (s *PixAutomaticService) GetAuthorization(ctx context.Context, id string) (PixAutomaticAuthorization, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `PixAutomaticAuthorization`, `*Response`, `error`

GetAuthorization retrieves a single Pix Automático authorization
(GET /v3/pix/automatic/authorizations/{id}).

```go
func (s *PixAutomaticService) GetPaymentInstruction(ctx context.Context, id string) (PixAutomaticPaymentInstruction, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `PixAutomaticPaymentInstruction`, `*Response`, `error`

GetPaymentInstruction retrieves a single Pix Automático payment instruction
(GET /v3/pix/automatic/paymentInstructions/{id}).

```go
func (s *PixAutomaticService) ListAuthorizations(ctx context.Context, opts PixAutomaticAuthorizationListOptions) (Page[PixAutomaticAuthorization], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts PixAutomaticAuthorizationListOptions`
- **Retornos:** `Page[PixAutomaticAuthorization]`, `*Response`, `error`

ListAuthorizations retrieves a [Page] of Pix Automático authorizations
(GET /v3/pix/automatic/authorizations).

```go
func (s *PixAutomaticService) ListPaymentInstructions(ctx context.Context, opts PixAutomaticInstructionListOptions) (Page[PixAutomaticPaymentInstruction], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts PixAutomaticInstructionListOptions`
- **Retornos:** `Page[PixAutomaticPaymentInstruction]`, `*Response`, `error`

ListPaymentInstructions retrieves Pix Automático payment instructions
(GET /v3/pix/automatic/paymentInstructions).

```go
func (s *PixAutomaticService) RetryPaymentInstruction(ctx context.Context, id string, in PixAutomaticInstructionRetryRequest) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `in PixAutomaticInstructionRetryRequest`
- **Retornos:** `*Response`, `error`

RetryPaymentInstruction schedules a retry for a Pix Automático payment
instruction (POST /v3/pix/automatic/paymentInstructions/{id}/retries). It is
never retried automatically.

#### `type PixExternalKey` (struct)

```go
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
```

PixExternalKey holds DICT lookup results for an external Pix key
(GET /v3/pix/addressKeys/external). Formatting, logging, and public JSON
marshaling redact key and owner data.

**Campos:**

- `Key` (`string`) — tag ``json:"key"``: Key is the queried Pix key.
- `Type` (`PixKeyType`) — tag ``json:"type"``: Type is the Pix key type.
- `ISPB` (`string`) — tag ``json:"ispb"``: ISPB is the institution ISPB code.
- `ISPBName` (`string`) — tag ``json:"ispbName"``: ISPBName is the institution name.
- `FinancialInstitution` (`*PixExternalKeyInstitution`) — tag ``json:"financialInstitution"``: FinancialInstitution holds detailed institution metadata.
- `Owner` (`*PixExternalKeyOwner`) — tag ``json:"owner"``: Owner holds the key owner's name and document.

**Métodos:**

```go
func (PixExternalKey) Format(f fmt.State, _ rune)
```

- **Parâmetros:** `f fmt.State`, `_ rune`

Format redacts key and owner data for all fmt verbs.

```go
func (PixExternalKey) GoString() string
```

- **Retornos:** `string`

GoString redacts key and owner data in %#v formatting.

```go
func (PixExternalKey) LogValue() slog.Value
```

- **Retornos:** `slog.Value`

LogValue redacts key and owner data in slog output.

```go
func (PixExternalKey) String() string
```

- **Retornos:** `string`

String redacts key and owner data.

#### `type PixExternalKeyBank` (struct)

```go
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
```

PixExternalKeyBank identifies the bank of an external Pix key.

**Campos:**

- `Object` (`string`) — tag ``json:"object"``: Object is the resource type.
- `ID` (`int`) — tag ``json:"id"``: ID is the internal bank identifier.
- `Code` (`string`) — tag ``json:"code"``: Code is the COMPE bank code.
- `Name` (`string`) — tag ``json:"name"``: Name is the bank name.

#### `type PixExternalKeyInstitution` (struct)

```go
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
```

PixExternalKeyInstitution identifies the financial institution of an external
Pix key.

**Campos:**

- `ID` (`int`) — tag ``json:"id"``: ID is the institution identifier.
- `Code` (`string`) — tag ``json:"code"``: Code is the institution code.
- `Name` (`string`) — tag ``json:"name"``: Name is the institution name.
- `Bank` (`*PixExternalKeyBank`) — tag ``json:"bank"``: Bank holds associated bank details.

#### `type PixExternalKeyOwner` (struct)

```go
type PixExternalKeyOwner struct {
	// Name is the key owner's full name.
	Name string `json:"name"`
	// CPFCNPJ is the key owner's CPF or CNPJ.
	CPFCNPJ string `json:"cpfCnpj"`
}
```

PixExternalKeyOwner holds owner details of a queried external Pix key.
Formatting, logging, and public JSON marshaling redact owner identity.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the key owner's full name.
- `CPFCNPJ` (`string`) — tag ``json:"cpfCnpj"``: CPFCNPJ is the key owner's CPF or CNPJ.

**Métodos:**

```go
func (PixExternalKeyOwner) Format(f fmt.State, _ rune)
```

- **Parâmetros:** `f fmt.State`, `_ rune`

Format redacts owner data for all fmt verbs.

```go
func (PixExternalKeyOwner) GoString() string
```

- **Retornos:** `string`

GoString redacts owner data in %#v formatting.

```go
func (PixExternalKeyOwner) LogValue() slog.Value
```

- **Retornos:** `slog.Value`

LogValue redacts owner data in slog output.

```go
func (PixExternalKeyOwner) String() string
```

- **Retornos:** `string`

String redacts owner data.

#### `type PixKeyQRCode` (struct)

```go
type PixKeyQRCode struct {
	// EncodedImage is the base64-encoded PNG image.
	EncodedImage string `json:"encodedImage"`
	// Payload is the Pix copy-and-paste payload.
	Payload string `json:"payload"`
}
```

PixKeyQRCode holds the static QR code image and payload for a Pix key.

**Campos:**

- `EncodedImage` (`string`) — tag ``json:"encodedImage"``: EncodedImage is the base64-encoded PNG image.
- `Payload` (`string`) — tag ``json:"payload"``: Payload is the Pix copy-and-paste payload.

#### `type PixKeyStatus` (named)

```go
type PixKeyStatus string
```

PixKeyStatus identifies the lifecycle state of a Pix address key.

#### `type PixKeyType` (named)

```go
type PixKeyType string
```

PixKeyType identifies the type of a Pix address key.

#### `type PixOriginalTransaction` (struct)

```go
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
```

PixOriginalTransaction references the original transaction in a Pix refund.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the original transaction identifier.
- `EndToEndIdentifier` (`string`) — tag ``json:"endToEndIdentifier"``: EndToEndIdentifier is the original E2E identifier.
- `Value` (`*Money`) — tag ``json:"value"``: Value is the original amount in BRL.
- `EffectiveDate` (`Date`) — tag ``json:"effectiveDate"``: EffectiveDate is the original effective date (YYYY-MM-DD).

#### `type PixQRCodeDecodeRequest` (struct)

```go
type PixQRCodeDecodeRequest struct {
	// Payload is the raw Pix copy-and-paste string (required).
	Payload string `json:"payload"`
	// ChangeValue sets the optional Pix Troco change amount in BRL.
	ChangeValue *Money `json:"changeValue,omitempty"`
	// ExpectedPaymentDate sets the intended payment date (YYYY-MM-DD).
	ExpectedPaymentDate *Date `json:"expectedPaymentDate,omitempty"`
}
```

PixQRCodeDecodeRequest holds parameters for decoding a Pix QR code payload
(POST /v3/pix/qrCodes/decode).

**Campos:**

- `Payload` (`string`) — tag ``json:"payload"``: Payload is the raw Pix copy-and-paste string (required).
- `ChangeValue` (`*Money`) — tag ``json:"changeValue,omitempty"``: ChangeValue sets the optional Pix Troco change amount in BRL.
- `ExpectedPaymentDate` (`*Date`) — tag ``json:"expectedPaymentDate,omitempty"``: ExpectedPaymentDate sets the intended payment date (YYYY-MM-DD).

#### `type PixQRCodeDecodeResult` (struct)

```go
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
```

PixQRCodeDecodeResult holds decoded Pix QR code details returned by
POST /v3/pix/qrCodes/decode. Formatting, logging, and public JSON marshaling
redact Pix key and party identities.

**Campos:**

- `Payload` (`string`) — tag ``json:"payload"``: Payload is the decoded EMV payload.
- `Type` (`string`) — tag ``json:"type"``: Type is the QR code type (STATIC, DYNAMIC).
- `TransactionOriginType` (`string`) — tag ``json:"transactionOriginType"``: TransactionOriginType is the transaction origin.
- `PixKey` (`string`) — tag ``json:"pixKey"``: PixKey is the destination Pix key.
- `ConciliationIdentifier` (`string`) — tag ``json:"conciliationIdentifier"``: ConciliationIdentifier is the txid.
- `DueDate` (`Date`) — tag ``json:"dueDate"``: DueDate is the due date (YYYY-MM-DD), when applicable.
- `ExpirationDate` (`string`) — tag ``json:"expirationDate"``: ExpirationDate is the expiration timestamp.
- `Finality` (`string`) — tag ``json:"finality"``: Finality is the cash value finality.
- `Value` (`*Money`) — tag ``json:"value"``: Value is the base amount in BRL.
- `ChangeValue` (`*Money`) — tag ``json:"changeValue"``: ChangeValue is the change amount in BRL.
- `Interest` (`*Money`) — tag ``json:"interest"``: Interest is accrued interest in BRL.
- `Fine` (`*Money`) — tag ``json:"fine"``: Fine is accrued fine in BRL.
- `Discount` (`*Money`) — tag ``json:"discount"``: Discount is discount amount in BRL.
- `TotalValue` (`*Money`) — tag ``json:"totalValue"``: TotalValue is the total payable amount in BRL.
- `CanBePaidWithDifferentValue` (`bool`) — tag ``json:"canBePaidWithDifferentValue"``: CanBePaidWithDifferentValue reports whether value can be overridden.
- `CanBeModifyChangeValue` (`bool`) — tag ``json:"canBeModifyChangeValue"``: CanBeModifyChangeValue reports whether change value can be modified.
- `Receiver` (`*PixQRCodeParty`) — tag ``json:"receiver"``: Receiver holds destination party details.
- `Payer` (`*PixQRCodeParty`) — tag ``json:"payer"``: Payer holds payer details, when present.
- `Description` (`string`) — tag ``json:"description"``: Description is the QR code description.
- `CanBePaid` (`bool`) — tag ``json:"canBePaid"``: CanBePaid reports whether the QR code can be paid.
- `CannotBePaidReason` (`string`) — tag ``json:"cannotBePaidReason"``: CannotBePaidReason explains why it cannot be paid, if any.

**Métodos:**

```go
func (PixQRCodeDecodeResult) Format(f fmt.State, _ rune)
```

- **Parâmetros:** `f fmt.State`, `_ rune`

Format redacts Pix key and party details for all fmt verbs.

```go
func (PixQRCodeDecodeResult) GoString() string
```

- **Retornos:** `string`

GoString redacts Pix key and party details in %#v formatting.

```go
func (PixQRCodeDecodeResult) LogValue() slog.Value
```

- **Retornos:** `slog.Value`

LogValue redacts Pix key and party details in slog output.

```go
func (PixQRCodeDecodeResult) String() string
```

- **Retornos:** `string`

String redacts Pix key and party details.

#### `type PixQRCodeParty` (struct)

```go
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
```

PixQRCodeParty holds payer or receiver identity details on a Pix QR code.
Formatting, logging, and public JSON marshaling redact personal documents.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the party's full name.
- `CPFCNPJ` (`string`) — tag ``json:"cpfCnpj"``: CPFCNPJ is the party's CPF or CNPJ.
- `TradingName` (`string`) — tag ``json:"tradingName,omitempty"``: TradingName is the receiver's trading name, if any.
- `PersonType` (`PersonType`) — tag ``json:"personType,omitempty"``: PersonType is FISICA or JURIDICA, if provided.
- `ISPB` (`string`) — tag ``json:"ispb,omitempty"``: ISPB is the receiver's ISPB code, if provided.
- `ISPBName` (`string`) — tag ``json:"ispbName,omitempty"``: ISPBName is the receiver's institution name, if provided.
- `AccountType` (`string`) — tag ``json:"accountType,omitempty"``: AccountType is the receiver's account type, if provided.

**Métodos:**

```go
func (PixQRCodeParty) Format(f fmt.State, _ rune)
```

- **Parâmetros:** `f fmt.State`, `_ rune`

Format redacts party identity for all fmt verbs.

```go
func (PixQRCodeParty) GoString() string
```

- **Retornos:** `string`

GoString redacts party identity in %#v formatting.

```go
func (PixQRCodeParty) LogValue() slog.Value
```

- **Retornos:** `slog.Value`

LogValue redacts party identity in slog output.

```go
func (PixQRCodeParty) String() string
```

- **Retornos:** `string`

String redacts party identity.

#### `type PixQRCodePayInput` (struct)

```go
type PixQRCodePayInput struct {
	// Payload is the Pix copy-and-paste string (required).
	Payload string `json:"payload"`
	// ChangeValue sets the optional Pix Troco change amount in BRL.
	ChangeValue *Money `json:"changeValue,omitempty"`
}
```

PixQRCodePayInput identifies the QR code payload to pay inside
[PixQRCodePayRequest].

**Campos:**

- `Payload` (`string`) — tag ``json:"payload"``: Payload is the Pix copy-and-paste string (required).
- `ChangeValue` (`*Money`) — tag ``json:"changeValue,omitempty"``: ChangeValue sets the optional Pix Troco change amount in BRL.

#### `type PixQRCodePayRequest` (struct)

```go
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
```

PixQRCodePayRequest holds parameters for paying a Pix QR code
(POST /v3/pix/qrCodes/pay).

**Campos:**

- `QRCode` (`PixQRCodePayInput`) — tag ``json:"qrCode"``: QRCode holds the QR code payload (required).
- `Value` (`Money`) — tag ``json:"value"``: Value is the payment amount in BRL (required).
- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description is the optional payment note.
- `ScheduleDate` (`*Date`) — tag ``json:"scheduleDate,omitempty"``: ScheduleDate schedules the payment for a future date (YYYY-MM-DD).

#### `type PixRecurringExternalAccount` (struct)

```go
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
```

PixRecurringExternalAccount holds counterparty details on a recurring Pix
transaction. Formatting, logging, and public JSON marshaling redact it.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the counterparty name.
- `CPFCNPJ` (`string`) — tag ``json:"cpfCnpj"``: CPFCNPJ is the counterparty CPF or CNPJ.
- `PixKey` (`string`) — tag ``json:"pixKey"``: PixKey is the counterparty Pix key.
- `FinancialInstitutionName` (`string`) — tag ``json:"financialInstitutionName"``: FinancialInstitutionName is the institution name.

**Métodos:**

```go
func (PixRecurringExternalAccount) Format(f fmt.State, _ rune)
```

- **Parâmetros:** `f fmt.State`, `_ rune`

Format redacts counterparty details for all fmt verbs.

```go
func (PixRecurringExternalAccount) GoString() string
```

- **Retornos:** `string`

GoString redacts counterparty details in %#v formatting.

```go
func (PixRecurringExternalAccount) LogValue() slog.Value
```

- **Retornos:** `slog.Value`

LogValue redacts counterparty details in slog output.

```go
func (PixRecurringExternalAccount) String() string
```

- **Retornos:** `string`

String redacts counterparty details.

#### `type PixRecurringListOptions` (struct)

```go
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
```

PixRecurringListOptions configures pagination and filters for
GET /v3/pix/transactions/recurrings.

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions holds pagination parameters.
- `Status` (`string`): Status filters by recurrence status.
- `Value` (`*Money`): Value filters by exact BRL value.
- `SearchText` (`string`): SearchText filters by free-text search.

#### `type PixRecurringService` (struct)

```go
type PixRecurringService struct {
	// client is the parent [Client] used to execute HTTP requests.
	client *Client
}
```

PixRecurringService provides Pix Recorrente operations
(/v3/pix/transactions/recurrings). It is safe for concurrent use.

**Métodos:**

```go
func (s *PixRecurringService) All(ctx context.Context, opts PixRecurringListOptions) iter.Seq2[PixRecurringTransaction, error]
```

- **Parâmetros:** `ctx context.Context`, `opts PixRecurringListOptions`
- **Retornos:** `iter.Seq2[PixRecurringTransaction, error]`

All returns a lazy [iter.Seq2] iterator over all recurring Pix transactions.

```go
func (s *PixRecurringService) Cancel(ctx context.Context, id string) (PixRecurringTransaction, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `PixRecurringTransaction`, `*Response`, `error`

Cancel cancels a recurring Pix transaction
(POST /v3/pix/transactions/recurrings/{id}/cancel). It is never retried
automatically.

```go
func (s *PixRecurringService) CancelItem(ctx context.Context, itemID string) (PixRecurringTransactionItem, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `itemID string`
- **Retornos:** `PixRecurringTransactionItem`, `*Response`, `error`

CancelItem cancels a single scheduled occurrence of a recurring Pix
transaction (POST /v3/pix/transactions/recurrings/items/{id}/cancel). It is
never retried automatically.

```go
func (s *PixRecurringService) Get(ctx context.Context, id string) (PixRecurringTransaction, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `PixRecurringTransaction`, `*Response`, `error`

Get retrieves a single recurring Pix transaction
(GET /v3/pix/transactions/recurrings/{id}).

```go
func (s *PixRecurringService) List(ctx context.Context, opts PixRecurringListOptions) (Page[PixRecurringTransaction], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts PixRecurringListOptions`
- **Retornos:** `Page[PixRecurringTransaction]`, `*Response`, `error`

List retrieves a [Page] of recurring Pix transactions
(GET /v3/pix/transactions/recurrings).

```go
func (s *PixRecurringService) ListItems(ctx context.Context, id string, opts ListOptions) (Page[PixRecurringTransactionItem], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `opts ListOptions`
- **Retornos:** `Page[PixRecurringTransactionItem]`, `*Response`, `error`

ListItems retrieves occurrences belonging to recurring Pix transaction id
(GET /v3/pix/transactions/recurrings/{id}/items).

#### `type PixRecurringTransaction` (struct)

```go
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
```

PixRecurringTransaction represents a scheduled recurring Pix series.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the unique recurrence identifier.
- `Status` (`string`) — tag ``json:"status"``: Status is the recurrence status.
- `Origin` (`string`) — tag ``json:"origin"``: Origin is the recurrence origin.
- `Value` (`Money`) — tag ``json:"value"``: Value is the per-occurrence amount in BRL.
- `Quantity` (`int`) — tag ``json:"quantity"``: Quantity is the total number of occurrences.
- `StartDate` (`Date`) — tag ``json:"startDate"``: StartDate is the first scheduled date (YYYY-MM-DD).
- `FinishDate` (`Date`) — tag ``json:"finishDate"``: FinishDate is the last scheduled date (YYYY-MM-DD).
- `CanBeCancelled` (`bool`) — tag ``json:"canBeCancelled"``: CanBeCancelled reports whether the recurrence can be canceled.
- `Frequency` (`string`) — tag ``json:"frequency"``: Frequency is the recurrence frequency.
- `ExternalAccount` (`*PixRecurringExternalAccount`) — tag ``json:"externalAccount"``: ExternalAccount holds counterparty details.

#### `type PixRecurringTransactionItem` (struct)

```go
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
```

PixRecurringTransactionItem represents a single occurrence inside a
[PixRecurringTransaction].

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the unique item identifier.
- `Status` (`string`) — tag ``json:"status"``: Status is the item status.
- `ScheduledDate` (`Date`) — tag ``json:"scheduledDate"``: ScheduledDate is the scheduled execution date (YYYY-MM-DD).
- `Value` (`Money`) — tag ``json:"value"``: Value is the occurrence amount in BRL.
- `RecurrenceNumber` (`int`) — tag ``json:"recurrenceNumber"``: RecurrenceNumber is the 1-based occurrence index.
- `Quantity` (`int`) — tag ``json:"quantity"``: Quantity is the total number of occurrences in the series.
- `RefusalReasonDescription` (`string`) — tag ``json:"refusalReasonDescription"``: RefusalReasonDescription explains why the item was refused, if any.
- `CanBeCancelled` (`bool`) — tag ``json:"canBeCancelled"``: CanBeCancelled reports whether this occurrence can be canceled.
- `ExternalAccount` (`*PixRecurringExternalAccount`) — tag ``json:"externalAccount"``: ExternalAccount holds counterparty details.

#### `type PixService` (struct)

```go
type PixService struct {
	// Automatic provides Pix Automático authorization and instruction operations.
	Automatic *PixAutomaticService
	// Recurring provides Pix Recorrente operations.
	Recurring *PixRecurringService

	// client is the parent [Client] used to execute HTTP requests.
	client *Client
}
```

PixService provides operations for Pix keys, static QR codes, Pix
transactions, Pix Automático ([PixService.Automatic]), and Pix Recorrente
([PixService.Recurring]). It is safe for concurrent use.

**Campos:**

- `Automatic` (`*PixAutomaticService`): Automatic provides Pix Automático authorization and instruction operations.
- `Recurring` (`*PixRecurringService`): Recurring provides Pix Recorrente operations.

**Métodos:**

```go
func (s *PixService) AllTransactions(ctx context.Context, opts PixTransactionListOptions) iter.Seq2[PixTransaction, error]
```

- **Parâmetros:** `ctx context.Context`, `opts PixTransactionListOptions`
- **Retornos:** `iter.Seq2[PixTransaction, error]`

AllTransactions returns a lazy [iter.Seq2] iterator over all Pix
transactions matching opts.

```go
func (s *PixService) CancelTransaction(ctx context.Context, id string) (PixTransaction, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `PixTransaction`, `*Response`, `error`

CancelTransaction cancels a scheduled Pix transaction
(POST /v3/pix/transactions/{id}/cancel). It is never retried automatically.

```go
func (s *PixService) CreateKey(ctx context.Context, in PixAddressKeyCreate) (PixAddressKey, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in PixAddressKeyCreate`
- **Retornos:** `PixAddressKey`, `*Response`, `error`

CreateKey registers a new Pix address key (POST /v3/pix/addressKeys). It is
never retried automatically.

```go
func (s *PixService) CreateStaticQRCode(ctx context.Context, in PixStaticQRCodeCreate) (PixStaticQRCode, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in PixStaticQRCodeCreate`
- **Retornos:** `PixStaticQRCode`, `*Response`, `error`

CreateStaticQRCode creates a static Pix QR code
(POST /v3/pix/qrCodes/static). It is never retried automatically.

```go
func (s *PixService) DecodeQRCode(ctx context.Context, in PixQRCodeDecodeRequest) (PixQRCodeDecodeResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in PixQRCodeDecodeRequest`
- **Retornos:** `PixQRCodeDecodeResult`, `*Response`, `error`

DecodeQRCode decodes a Pix QR code payload before paying
(POST /v3/pix/qrCodes/decode). It is never retried automatically.

```go
func (s *PixService) DeleteKey(ctx context.Context, id string) (PixAddressKey, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `PixAddressKey`, `*Response`, `error`

DeleteKey removes a Pix address key by id (DELETE /v3/pix/addressKeys/{id}).
It is never retried automatically.

```go
func (s *PixService) DeleteStaticQRCode(ctx context.Context, id string) (PixStaticQRCodeDeleteResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `PixStaticQRCodeDeleteResult`, `*Response`, `error`

DeleteStaticQRCode removes a static Pix QR code
(DELETE /v3/pix/qrCodes/static/{id}). It is never retried automatically.

```go
func (s *PixService) GetKey(ctx context.Context, id string) (PixAddressKey, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `PixAddressKey`, `*Response`, `error`

GetKey retrieves a single Pix address key by id
(GET /v3/pix/addressKeys/{id}).

```go
func (s *PixService) GetTransaction(ctx context.Context, id string) (PixTransaction, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `PixTransaction`, `*Response`, `error`

GetTransaction retrieves a single Pix transaction by id
(GET /v3/pix/transactions/{id}).

```go
func (s *PixService) ListKeys(ctx context.Context, opts PixAddressKeyListOptions) (Page[PixAddressKey], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts PixAddressKeyListOptions`
- **Retornos:** `Page[PixAddressKey]`, `*Response`, `error`

ListKeys retrieves Pix address keys (GET /v3/pix/addressKeys).

```go
func (s *PixService) ListTransactions(ctx context.Context, opts PixTransactionListOptions) (Page[PixTransaction], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts PixTransactionListOptions`
- **Retornos:** `Page[PixTransaction]`, `*Response`, `error`

ListTransactions retrieves a [Page] of [PixTransaction] resources
(GET /v3/pix/transactions).

```go
func (s *PixService) LookupExternalKey(ctx context.Context, keyType PixKeyType, key string) (PixExternalKey, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `keyType PixKeyType`, `key string`
- **Retornos:** `PixExternalKey`, `*Response`, `error`

LookupExternalKey queries an external Pix key in DICT
(GET /v3/pix/addressKeys/external).

```go
func (s *PixService) PayQRCode(ctx context.Context, in PixQRCodePayRequest) (PixTransaction, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in PixQRCodePayRequest`
- **Retornos:** `PixTransaction`, `*Response`, `error`

PayQRCode pays a Pix QR code (POST /v3/pix/qrCodes/pay). Because this
operation moves money, it is never retried automatically on 5xx or dropped
connections.

```go
func (s *PixService) TokenBucket(ctx context.Context) (PixTokenBucket, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `PixTokenBucket`, `*Response`, `error`

TokenBucket retrieves DICT lookup token bucket availability
(GET /v3/pix/tokenBucket/addressKey).

#### `type PixStaticQRCode` (struct)

```go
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
```

PixStaticQRCode represents a static Pix QR code returned by
POST /v3/pix/qrCodes/static.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the unique static QR code identifier.
- `EncodedImage` (`string`) — tag ``json:"encodedImage"``: EncodedImage is the base64-encoded PNG image.
- `Payload` (`string`) — tag ``json:"payload"``: Payload is the Pix copy-and-paste EMV payload.
- `AllowsMultiplePayments` (`bool`) — tag ``json:"allowsMultiplePayments"``: AllowsMultiplePayments reports whether multiple payments are allowed.
- `ExpirationDate` (`string`) — tag ``json:"expirationDate"``: ExpirationDate is the expiration timestamp.
- `ExternalReference` (`string`) — tag ``json:"externalReference"``: ExternalReference is the caller's external identifier.
- `Description` (`string`) — tag ``json:"description"``: Description is the QR code description.

#### `type PixStaticQRCodeCreate` (struct)

```go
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
```

PixStaticQRCodeCreate holds parameters for creating a static Pix QR code
(POST /v3/pix/qrCodes/static). Formatting, logging, and public JSON
marshaling redact the address key.

**Campos:**

- `AddressKey` (`*string`) — tag ``json:"addressKey,omitempty"``: AddressKey is the Pix key receiving funds.
- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description is the QR code description.
- `Value` (`*Money`) — tag ``json:"value,omitempty"``: Value is the optional fixed amount in BRL.
- `OutputFormat` (`*string`) — tag ``json:"format,omitempty"``: OutputFormat selects output format ("ALL", "IMAGE", "PAYLOAD").
- `ExpirationDate` (`*string`) — tag ``json:"expirationDate,omitempty"``: ExpirationDate sets expiration timestamp ("YYYY-MM-DD HH:MM:SS").
- `ExpirationSeconds` (`*int`) — tag ``json:"expirationSeconds,omitempty"``: ExpirationSeconds sets expiration in seconds.
- `AllowsMultiplePayments` (`*bool`) — tag ``json:"allowsMultiplePayments,omitempty"``: AllowsMultiplePayments allows reuse when true.
- `ExternalReference` (`*string`) — tag ``json:"externalReference,omitempty"``: ExternalReference is the caller's external identifier.

**Métodos:**

```go
func (PixStaticQRCodeCreate) Format(f fmt.State, _ rune)
```

- **Parâmetros:** `f fmt.State`, `_ rune`

Format redacts the address key for all fmt verbs.

```go
func (PixStaticQRCodeCreate) GoString() string
```

- **Retornos:** `string`

GoString redacts the address key in %#v formatting.

```go
func (PixStaticQRCodeCreate) LogValue() slog.Value
```

- **Retornos:** `slog.Value`

LogValue redacts the address key in slog output.

```go
func (PixStaticQRCodeCreate) String() string
```

- **Retornos:** `string`

String redacts the address key.

#### `type PixStaticQRCodeDeleteResult` (struct)

```go
type PixStaticQRCodeDeleteResult struct {
	// ID is the deleted static QR code identifier.
	ID string `json:"id"`
	// Deleted reports whether the QR code was removed.
	Deleted bool `json:"deleted"`
}
```

PixStaticQRCodeDeleteResult holds confirmation returned by
DELETE /v3/pix/qrCodes/static/{id}.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the deleted static QR code identifier.
- `Deleted` (`bool`) — tag ``json:"deleted"``: Deleted reports whether the QR code was removed.

#### `type PixTokenBucket` (struct)

```go
type PixTokenBucket struct {
	// Capacity is the maximum token bucket capacity.
	Capacity int `json:"capacity"`
	// Remaining is the number of remaining tokens.
	Remaining int `json:"remaining"`
}
```

PixTokenBucket holds DICT lookup token bucket capacity and remaining tokens
(GET /v3/pix/tokenBucket/addressKey).

**Campos:**

- `Capacity` (`int`) — tag ``json:"capacity"``: Capacity is the maximum token bucket capacity.
- `Remaining` (`int`) — tag ``json:"remaining"``: Remaining is the number of remaining tokens.

#### `type PixTransaction` (struct)

```go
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
```

PixTransaction represents a Pix transaction returned by the Asaas API.
Formatting, logging, and public JSON marshaling redact addressKey and
counterparty data.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the unique Pix transaction identifier.
- `EndToEndIdentifier` (`string`) — tag ``json:"endToEndIdentifier"``: EndToEndIdentifier is the Bacen E2E identifier.
- `Finality` (`string`) — tag ``json:"finality"``: Finality is the cash value finality.
- `Value` (`Money`) — tag ``json:"value"``: Value is the transaction amount in BRL.
- `ChangeValue` (`*Money`) — tag ``json:"changeValue"``: ChangeValue is the change amount in BRL.
- `RefundedValue` (`*Money`) — tag ``json:"refundedValue"``: RefundedValue is the refunded amount in BRL.
- `DateCreated` (`string`) — tag ``json:"dateCreated"``: DateCreated is the creation timestamp.
- `EffectiveDate` (`string`) — tag ``json:"effectiveDate"``: EffectiveDate is the settlement timestamp.
- `ScheduledDate` (`Date`) — tag ``json:"scheduledDate"``: ScheduledDate is the scheduled execution date (YYYY-MM-DD).
- `Status` (`PixTransactionStatus`) — tag ``json:"status"``: Status is the transaction status.
- `Type` (`PixTransactionType`) — tag ``json:"type"``: Type is the transaction direction/type.
- `OriginType` (`string`) — tag ``json:"originType"``: OriginType is the origin channel.
- `ConciliationIdentifier` (`string`) — tag ``json:"conciliationIdentifier"``: ConciliationIdentifier is the txid.
- `Description` (`string`) — tag ``json:"description"``: Description is the transaction description.
- `TransactionReceiptURL` (`string`) — tag ``json:"transactionReceiptUrl"``: TransactionReceiptURL is the receipt URL.
- `ChargedFeeValue` (`*Money`) — tag ``json:"chargedFeeValue"``: ChargedFeeValue is the fee charged in BRL.
- `CanBeRefunded` (`bool`) — tag ``json:"canBeRefunded"``: CanBeRefunded reports whether the transaction can be refunded.
- `RefundDisabledReason` (`string`) — tag ``json:"refundDisabledReason"``: RefundDisabledReason explains why refund is disabled.
- `RefusalReason` (`string`) — tag ``json:"refusalReason"``: RefusalReason explains why the transaction was refused.
- `CanBeCanceled` (`bool`) — tag ``json:"canBeCanceled"``: CanBeCanceled reports whether a scheduled transaction can be canceled.
- `OriginalTransaction` (`*PixOriginalTransaction`) — tag ``json:"originalTransaction"``: OriginalTransaction references the original transaction for refunds.
- `ExternalAccount` (`*PixTransactionExternalAccount`) — tag ``json:"externalAccount"``: ExternalAccount holds counterparty account details.
- `QRCode` (`*PixTransactionQRCode`) — tag ``json:"qrCode"``: QRCode holds QR code details, if paid via QR code.
- `Payment` (`string`) — tag ``json:"payment"``: Payment is the associated Asaas payment ID, if any.
- `AddressKey` (`string`) — tag ``json:"addressKey"``: AddressKey is the Pix key used.
- `AddressKeyType` (`PixKeyType`) — tag ``json:"addressKeyType"``: AddressKeyType is the Pix key type.
- `TransferID` (`string`) — tag ``json:"transferId"``: TransferID is the associated transfer ID, if any.
- `ExternalReference` (`string`) — tag ``json:"externalReference"``: ExternalReference is the caller's external identifier.
- `POSTerminal` (`bool`) — tag ``json:"posTerminal"``: POSTerminal reports whether originated from a POS terminal.

**Métodos:**

```go
func (PixTransaction) Format(f fmt.State, _ rune)
```

- **Parâmetros:** `f fmt.State`, `_ rune`

Format redacts Pix key and counterparty details for all fmt verbs.

```go
func (PixTransaction) GoString() string
```

- **Retornos:** `string`

GoString redacts Pix key and counterparty details in %#v formatting.

```go
func (PixTransaction) LogValue() slog.Value
```

- **Retornos:** `slog.Value`

LogValue redacts Pix key and counterparty details in slog output.

```go
func (PixTransaction) String() string
```

- **Retornos:** `string`

String redacts Pix key and counterparty details.

#### `type PixTransactionExternalAccount` (struct)

```go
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
```

PixTransactionExternalAccount holds counterparty account details on a Pix
transaction. Formatting, logging, and public JSON marshaling redact it.

**Campos:**

- `ISPB` (`string`) — tag ``json:"ispb"``: ISPB is the counterparty institution ISPB.
- `ISPBName` (`string`) — tag ``json:"ispbName"``: ISPBName is the counterparty institution name.
- `Name` (`string`) — tag ``json:"name"``: Name is the counterparty name.
- `CPFCNPJ` (`string`) — tag ``json:"cpfCnpj"``: CPFCNPJ is the counterparty CPF or CNPJ.
- `AddressKey` (`string`) — tag ``json:"addressKey"``: AddressKey is the counterparty Pix key.
- `AddressKeyType` (`PixKeyType`) — tag ``json:"addressKeyType"``: AddressKeyType is the counterparty Pix key type.

**Métodos:**

```go
func (PixTransactionExternalAccount) Format(f fmt.State, _ rune)
```

- **Parâmetros:** `f fmt.State`, `_ rune`

Format redacts counterparty details for all fmt verbs.

```go
func (PixTransactionExternalAccount) GoString() string
```

- **Retornos:** `string`

GoString redacts counterparty details in %#v formatting.

```go
func (PixTransactionExternalAccount) LogValue() slog.Value
```

- **Retornos:** `slog.Value`

LogValue redacts counterparty details in slog output.

```go
func (PixTransactionExternalAccount) String() string
```

- **Retornos:** `string`

String redacts counterparty details.

#### `type PixTransactionListOptions` (struct)

```go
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
```

PixTransactionListOptions configures pagination and filters for listing Pix
transactions (GET /v3/pix/transactions).

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions holds pagination parameters.
- `Status` (`PixTransactionStatus`): Status filters by transaction status.
- `Type` (`PixTransactionType`): Type filters by transaction type.
- `EndToEndIdentifier` (`string`): EndToEndIdentifier filters by Bacen E2E identifier.

#### `type PixTransactionQRCode` (struct)

```go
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
```

PixTransactionQRCode holds QR code details inside a [PixTransaction].

**Campos:**

- `Payer` (`*PixQRCodeParty`) — tag ``json:"payer"``: Payer holds payer identity details.
- `ConciliationIdentifier` (`string`) — tag ``json:"conciliationIdentifier"``: ConciliationIdentifier is the txid.
- `OriginalValue` (`*Money`) — tag ``json:"originalValue"``: OriginalValue is the original QR code amount in BRL.
- `DueDate` (`Date`) — tag ``json:"dueDate"``: DueDate is the due date (YYYY-MM-DD).
- `Interest` (`*Money`) — tag ``json:"interest"``: Interest is accrued interest in BRL.
- `Fine` (`*Money`) — tag ``json:"fine"``: Fine is accrued fine in BRL.
- `Discount` (`*Money`) — tag ``json:"discount"``: Discount is discount amount in BRL.
- `ExpirationDate` (`string`) — tag ``json:"expirationDate"``: ExpirationDate is the expiration timestamp.
- `Description` (`string`) — tag ``json:"description"``: Description is the QR code description.

#### `type PixTransactionStatus` (named)

```go
type PixTransactionStatus string
```

PixTransactionStatus identifies the state of a Pix transaction.

#### `type PixTransactionType` (named)

```go
type PixTransactionType string
```

PixTransactionType identifies the direction or kind of a Pix transaction.

#### `type RateLimit` (struct)

```go
type RateLimit struct {
	// Limit is the maximum number of requests permitted in the current window
	// (RateLimit-Limit).
	Limit int
	// Remaining is the number of requests left in the current window
	// (RateLimit-Remaining).
	Remaining int
	// Reset is the duration until the current rate limit window resets
	// (RateLimit-Reset, in seconds).
	Reset time.Duration
	// Present reports whether at least one valid RateLimit-* header was
	// included in the response.
	Present bool
}
```

RateLimit holds quota metadata parsed from RateLimit-Limit,
RateLimit-Remaining, and RateLimit-Reset HTTP response headers.

**Campos:**

- `Limit` (`int`): Limit is the maximum number of requests permitted in the current window
- `Remaining` (`int`): Remaining is the number of requests left in the current window
- `Reset` (`time.Duration`): Reset is the duration until the current rate limit window resets
- `Present` (`bool`): Present reports whether at least one valid RateLimit-* header was

#### `type RefundStatus` (named)

```go
type RefundStatus string
```

RefundStatus identifies the processing state of a payment or installment refund.

#### `type Response` (struct)

```go
type Response struct {
	// StatusCode is the HTTP status code returned by the server.
	StatusCode int
	// Header is a copy of the HTTP response headers.
	Header http.Header
	// RequestID is the request identifier returned by the server, if present.
	RequestID string
	// RateLimit holds quota metadata parsed from RateLimit-* response headers.
	RateLimit RateLimit
}
```

Response holds metadata returned by an HTTP call to the Asaas API.

**Campos:**

- `StatusCode` (`int`): StatusCode is the HTTP status code returned by the server.
- `Header` (`http.Header`): Header is a copy of the HTTP response headers.
- `RequestID` (`string`): RequestID is the request identifier returned by the server, if present.
- `RateLimit` (`RateLimit`): RateLimit holds quota metadata parsed from RateLimit-* response headers.

#### `type ResponseDecodeError` (struct)

```go
type ResponseDecodeError struct {
	// StatusCode is the HTTP status code of the successful response.
	StatusCode int
	// RequestID is the server-assigned request identifier, if present.
	RequestID string
	// Body holds up to 64 KiB of the raw response body for inspection.
	Body []byte
	// Err is the underlying JSON decoding error.
	Err error
}
```

ResponseDecodeError reports that the API returned a successful (2xx)
response whose body could not be decoded into the expected Go type, for
example because the API added a field with an unexpected type. The operation
was accepted by the API: callers must not repeat a write (charge, refund, or
transfer) blindly after this error. Query the resource first to learn its
real state. Match it with [errors.As]. The raw body is kept, bounded, in
[ResponseDecodeError.Body] for inspection and never appears in
[ResponseDecodeError.Error], in logs, or in formatted output, so card
numbers, card tokens, and holder data returned by the API never leak.

**Campos:**

- `StatusCode` (`int`): StatusCode is the HTTP status code of the successful response.
- `RequestID` (`string`): RequestID is the server-assigned request identifier, if present.
- `Body` (`[]byte`): Body holds up to 64 KiB of the raw response body for inspection.
- `Err` (`error`): Err is the underlying JSON decoding error.

**Métodos:**

```go
func (e *ResponseDecodeError) Error() string
```

- **Retornos:** `string`

Error implements the error interface. It reports the status and request ID
without the raw body or any credential or card data.

```go
func (e *ResponseDecodeError) Unwrap() error
```

- **Retornos:** `error`

Unwrap exposes the underlying decoding error for [errors.Is] and
[errors.As].

#### `type RetryPolicy` (struct)

```go
type RetryPolicy struct {
	// MaxAttempts is the total number of attempts, including the initial request.
	// A value of 1 disables retries.
	MaxAttempts int
	// MinDelay is the base delay used for exponential backoff.
	MinDelay time.Duration
	// MaxDelay is the upper bound for backoff and Retry-After waits.
	MaxDelay time.Duration
}
```

RetryPolicy configures automatic retries for transient failures.

**Campos:**

- `MaxAttempts` (`int`): MaxAttempts is the total number of attempts, including the initial request.
- `MinDelay` (`time.Duration`): MinDelay is the base delay used for exponential backoff.
- `MaxDelay` (`time.Duration`): MaxDelay is the upper bound for backoff and Retry-After waits.

**Construtores:**

```go
func DefaultRetryPolicy() RetryPolicy
```

- **Retornos:** `RetryPolicy`

DefaultRetryPolicy returns the default retry policy used by [NewClient]:
up to 3 total attempts with exponential backoff from 200ms to 5s.

```go
func NoRetry() RetryPolicy
```

- **Retornos:** `RetryPolicy`

NoRetry returns a [RetryPolicy] that performs only a single attempt with no
retries.

#### `type SandboxService` (struct)

```go
type SandboxService struct {
	// client is the parent [Client] used to execute HTTP requests.
	client *Client
}
```

SandboxService provides sandbox-only simulation actions (/v3/sandbox/...).
Every method returns [ErrSandboxOnly] locally without making an HTTP request
when the [Client] is configured for [Production]. It is safe for concurrent
use.

**Métodos:**

```go
func (s *SandboxService) ApproveAccount(ctx context.Context) (MyAccountStatus, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `MyAccountStatus`, `*Response`, `error`

ApproveAccount approves the sandbox account
(POST /v3/sandbox/myAccount/approve).

```go
func (s *SandboxService) ConfirmPayment(ctx context.Context, paymentID string) (Payment, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `paymentID string`
- **Retornos:** `Payment`, `*Response`, `error`

ConfirmPayment simulates payment confirmation in sandbox
(POST /v3/sandbox/payment/{id}/confirm).

```go
func (s *SandboxService) ConfirmRefund(ctx context.Context, paymentID string) (Payment, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `paymentID string`
- **Retornos:** `Payment`, `*Response`, `error`

ConfirmRefund confirms a pending refund in sandbox
(POST /v3/sandbox/payment/{id}/refund/confirm).

```go
func (s *SandboxService) FailRefund(ctx context.Context, paymentID string) (Payment, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `paymentID string`
- **Retornos:** `Payment`, `*Response`, `error`

FailRefund fails a pending refund in sandbox
(POST /v3/sandbox/payment/{id}/refund/fail).

```go
func (s *SandboxService) ForceOverdue(ctx context.Context, paymentID string) (Payment, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `paymentID string`
- **Retornos:** `Payment`, `*Response`, `error`

ForceOverdue forces a payment into overdue status in sandbox
(POST /v3/sandbox/payment/{id}/overdue).

```go
func (s *SandboxService) SimulateChargeback(ctx context.Context, paymentID string) (PaymentChargeback, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `paymentID string`
- **Retornos:** `PaymentChargeback`, `*Response`, `error`

SimulateChargeback starts a simulated chargeback in sandbox
(POST /v3/sandbox/payment/{id}/chargeback).

```go
func (s *SandboxService) SimulateChargebackDispute(ctx context.Context, paymentID string) (PaymentChargeback, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `paymentID string`
- **Retornos:** `PaymentChargeback`, `*Response`, `error`

SimulateChargebackDispute moves a simulated chargeback to dispute in sandbox
(POST /v3/sandbox/payment/{id}/chargeback/dispute).

```go
func (s *SandboxService) SimulateChargebackDisputeLose(ctx context.Context, paymentID string) (PaymentChargeback, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `paymentID string`
- **Retornos:** `PaymentChargeback`, `*Response`, `error`

SimulateChargebackDisputeLose marks a simulated chargeback dispute as lost
in sandbox (POST /v3/sandbox/payment/{id}/chargeback/dispute/lose).

```go
func (s *SandboxService) SimulateChargebackDisputeWin(ctx context.Context, paymentID string) (PaymentChargeback, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `paymentID string`
- **Retornos:** `PaymentChargeback`, `*Response`, `error`

SimulateChargebackDisputeWin marks a simulated chargeback dispute as won in
sandbox (POST /v3/sandbox/payment/{id}/chargeback/dispute/win).

```go
func (s *SandboxService) UpdateAccountOpeningPermissionStatus(ctx context.Context, in SandboxUpdateAccountOpeningPermissionRequest) (AccountOpeningPermission, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SandboxUpdateAccountOpeningPermissionRequest`
- **Retornos:** `AccountOpeningPermission`, `*Response`, `error`

UpdateAccountOpeningPermissionStatus simulates a BC Protege+ status change
(POST /v3/sandbox/myAccount/accountOpeningPermission/updateStatus).

#### `type SandboxUpdateAccountOpeningPermissionRequest` (struct)

```go
type SandboxUpdateAccountOpeningPermissionRequest struct {
	// Status is the simulated BC Protege+ status (required).
	Status string `json:"status"`
}
```

SandboxUpdateAccountOpeningPermissionRequest updates the BC Protege+ status
in sandbox (POST /v3/sandbox/myAccount/accountOpeningPermission/updateStatus).

**Campos:**

- `Status` (`string`) — tag ``json:"status"``: Status is the simulated BC Protege+ status (required).

#### `type Secret` (struct)

```go
type Secret struct {
	// value points to the raw credential. fmt cannot call methods on values held
	// in unexported fields, so it prints them by reflection; behind a pointer it
	// prints an address instead of the credential.
	value *string
}
```

Secret wraps a sensitive credential string so that formatting, logging, and
text or JSON marshaling always emit a redacted placeholder instead of the
underlying value. The zero value is an empty secret. Two secrets with the same
content are not equal under ==; compare revealed values in constant time.

**Construtores:**

```go
func NewSecret(value string) Secret
```

- **Parâmetros:** `value string`
- **Retornos:** `Secret`

NewSecret returns a [Secret] containing value.

**Métodos:**

```go
func (s Secret) Format(state fmt.State, verb rune)
```

- **Parâmetros:** `state fmt.State`, `verb rune`

Format implements [fmt.Formatter] so every formatting verb, including %v,
%+v, %#v, %s, %q, and %x, emits a redacted value rather than the raw secret.

```go
func (s Secret) GoString() string
```

- **Retornos:** `string`

GoString implements [fmt.GoStringer] and always returns a redacted
representation.

```go
func (s Secret) IsZero() bool
```

- **Retornos:** `bool`

IsZero reports whether the secret holds an empty value.

```go
func (s Secret) LogValue() slog.Value
```

- **Retornos:** `slog.Value`

LogValue implements [slog.LogValuer] and always returns a redacted string
attribute.

```go
func (s Secret) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON implements [json.Marshaler] and always encodes the redacted
placeholder as a JSON string.

```go
func (s Secret) MarshalText() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalText implements [encoding.TextMarshaler] and always emits the redacted
placeholder.

```go
func (s Secret) Reveal() string
```

- **Retornos:** `string`

Reveal returns the raw underlying credential string. Callers must avoid
logging or persisting the returned value.

```go
func (s Secret) String() string
```

- **Retornos:** `string`

String implements [fmt.Stringer] and always returns a redacted placeholder.

```go
func (s *Secret) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a JSON string into s so one-time credentials returned
by the API (such as subaccount API keys) are immediately wrapped in a
[Secret] and never exposed by formatting, logging, or marshaling. Following
standard encoding/json convention, JSON null is a no-op.

#### `type SplitCancellationReason` (named)

```go
type SplitCancellationReason string
```

SplitCancellationReason identifies why a payment split was canceled.
It is a typed string so new reasons decode without error.

#### `type SplitListOptions` (struct)

```go
type SplitListOptions struct {
	// ListOptions holds pagination parameters (Limit, Offset, MaxPages).
	ListOptions
	// PaymentID filters splits belonging to a specific payment.
	PaymentID string
	// Status filters splits by status.
	Status SplitStatus
	// PaymentConfirmedDateFrom filters by payment confirmed date >= (paymentConfirmedDate[ge]).
	PaymentConfirmedDateFrom Date
	// PaymentConfirmedDateTo filters by payment confirmed date <= (paymentConfirmedDate[le]).
	PaymentConfirmedDateTo Date
	// CreditDateFrom filters by split credit date >= (creditDate[ge]).
	CreditDateFrom Date
	// CreditDateTo filters by split credit date <= (creditDate[le]).
	CreditDateTo Date
}
```

SplitListOptions configures pagination and filters for listing paid or
received splits.

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions holds pagination parameters (Limit, Offset, MaxPages).
- `PaymentID` (`string`): PaymentID filters splits belonging to a specific payment.
- `Status` (`SplitStatus`): Status filters splits by status.
- `PaymentConfirmedDateFrom` (`Date`): PaymentConfirmedDateFrom filters by payment confirmed date >= (paymentConfirmedDate[ge]).
- `PaymentConfirmedDateTo` (`Date`): PaymentConfirmedDateTo filters by payment confirmed date <= (paymentConfirmedDate[le]).
- `CreditDateFrom` (`Date`): CreditDateFrom filters by split credit date >= (creditDate[ge]).
- `CreditDateTo` (`Date`): CreditDateTo filters by split credit date <= (creditDate[le]).

#### `type SplitPaymentInfo` (struct)

```go
type SplitPaymentInfo struct {
	// ID is the unique Asaas payment identifier.
	ID string `json:"id"`
	// ExternalReference is the caller's external identifier on the payment.
	ExternalReference string `json:"externalReference"`
	// ConfirmedDate is the payment confirmation date (YYYY-MM-DD).
	ConfirmedDate Date `json:"confirmedDate"`
	// InvoiceNumber is the sequential Asaas invoice number.
	InvoiceNumber string `json:"invoiceNumber"`
}
```

SplitPaymentInfo holds summary information about the payment that generated
a paid or received split.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the unique Asaas payment identifier.
- `ExternalReference` (`string`) — tag ``json:"externalReference"``: ExternalReference is the caller's external identifier on the payment.
- `ConfirmedDate` (`Date`) — tag ``json:"confirmedDate"``: ConfirmedDate is the payment confirmation date (YYYY-MM-DD).
- `InvoiceNumber` (`string`) — tag ``json:"invoiceNumber"``: InvoiceNumber is the sequential Asaas invoice number.

#### `type SplitStatistics` (struct)

```go
type SplitStatistics struct {
	// Income is the total incoming split amount in BRL.
	Income Money `json:"income"`
	// Value is the total outgoing split amount in BRL.
	Value Money `json:"value"`
}
```

SplitStatistics holds pending split amounts returned by
GET /v3/finance/split/statistics.

**Campos:**

- `Income` (`Money`) — tag ``json:"income"``: Income is the total incoming split amount in BRL.
- `Value` (`Money`) — tag ``json:"value"``: Value is the total outgoing split amount in BRL.

#### `type SplitStatus` (named)

```go
type SplitStatus string
```

SplitStatus identifies the processing state of a payment split.

#### `type Subscription` (struct)

```go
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
```

Subscription represents an Asaas recurring subscription returned by the API.

**Campos:**

- `Object` (`string`) — tag ``json:"object"``: Object is the Asaas resource type ("subscription").
- `ID` (`string`) — tag ``json:"id"``: ID is the unique Asaas subscription identifier (e.g. "sub_000000000001").
- `DateCreated` (`Date`) — tag ``json:"dateCreated"``: DateCreated is the creation date (YYYY-MM-DD).
- `Customer` (`string`) — tag ``json:"customer"``: Customer is the unique identifier of the subscribed customer.
- `PaymentLink` (`string`) — tag ``json:"paymentLink"``: PaymentLink is the originating payment link identifier, if any.
- `CheckoutSession` (`string`) — tag ``json:"checkoutSession"``: CheckoutSession is the originating checkout session identifier, if any.
- `BillingType` (`BillingType`) — tag ``json:"billingType"``: BillingType is the payment method for generated charges.
- `Value` (`Money`) — tag ``json:"value"``: Value is the recurring charge amount in BRL.
- `NextDueDate` (`Date`) — tag ``json:"nextDueDate"``: NextDueDate is the due date of the next generated charge (YYYY-MM-DD).
- `EndDate` (`Date`) — tag ``json:"endDate"``: EndDate is the optional termination date of the subscription (YYYY-MM-DD).
- `Cycle` (`SubscriptionCycle`) — tag ``json:"cycle"``: Cycle is the recurrence billing cycle.
- `Description` (`string`) — tag ``json:"description"``: Description is the subscription description.
- `Status` (`SubscriptionStatus`) — tag ``json:"status"``: Status is the current subscription status.
- `Deleted` (`bool`) — tag ``json:"deleted"``: Deleted reports whether the subscription was soft-deleted.
- `MaxPayments` (`*int`) — tag ``json:"maxPayments"``: MaxPayments is the maximum number of charges to generate, if set.
- `ExternalReference` (`string`) — tag ``json:"externalReference"``: ExternalReference is the caller's external identifier.
- `Discount` (`*PaymentDiscount`) — tag ``json:"discount"``: Discount holds early-payment discount settings.
- `Fine` (`*PaymentFine`) — tag ``json:"fine"``: Fine holds late-payment fine settings.
- `Interest` (`*PaymentInterest`) — tag ``json:"interest"``: Interest holds late-payment monthly interest settings.
- `Split` (`[]SubscriptionSplit`) — tag ``json:"split"``: Split holds split rules configured for generated charges.
- `CreditCard` (`*CreditCardInfo`) — tag ``json:"creditCard"``: CreditCard holds masked card details for credit card subscriptions.
- `PixAutomaticAuthorizationMode` (`string`) — tag ``json:"pixAutomaticAuthorizationMode"``: PixAutomaticAuthorizationMode configures Pix Automático mode, if set.

#### `type SubscriptionCreate` (struct)

```go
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
```

SubscriptionCreate holds parameters for creating a subscription
(POST /v3/subscriptions).

**Campos:**

- `Customer` (`string`) — tag ``json:"customer"``: Customer is the unique Asaas customer identifier (required).
- `BillingType` (`BillingType`) — tag ``json:"billingType"``: BillingType is the payment method (required).
- `Value` (`Money`) — tag ``json:"value"``: Value is the recurring amount in BRL (required).
- `NextDueDate` (`Date`) — tag ``json:"nextDueDate"``: NextDueDate is the first due date in YYYY-MM-DD (required).
- `Cycle` (`SubscriptionCycle`) — tag ``json:"cycle"``: Cycle is the billing cycle (required).
- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description is the subscription description.
- `EndDate` (`*Date`) — tag ``json:"endDate,omitempty"``: EndDate limits the subscription to stop after this date.
- `MaxPayments` (`*int`) — tag ``json:"maxPayments,omitempty"``: MaxPayments limits the total number of generated charges.
- `ExternalReference` (`*string`) — tag ``json:"externalReference,omitempty"``: ExternalReference is the caller's external identifier.
- `Discount` (`*PaymentDiscount`) — tag ``json:"discount,omitempty"``: Discount configures early-payment discount rules.
- `Interest` (`*PaymentInterest`) — tag ``json:"interest,omitempty"``: Interest configures monthly late-payment interest.
- `Fine` (`*PaymentFine`) — tag ``json:"fine,omitempty"``: Fine configures late-payment fine.
- `Split` (`[]SubscriptionSplitInput`) — tag ``json:"split,omitempty"``: Split configures split destinations.
- `Callback` (`*PaymentCallback`) — tag ``json:"callback,omitempty"``: Callback configures post-payment redirect behavior.
- `PixAutomaticAuthorizationMode` (`*string`) — tag ``json:"pixAutomaticAuthorizationMode,omitempty"``: PixAutomaticAuthorizationMode configures Pix Automático mode.

#### `type SubscriptionCreateWithCreditCard` (struct)

```go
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
```

SubscriptionCreateWithCreditCard holds parameters for creating a credit card
subscription (POST /v3/subscriptions/). Formatting, logging, and public JSON
marshaling redact all sensitive card, holder, and token data.

**Campos:**

- `Customer` (`string`) — tag ``json:"customer"``: Customer is the unique Asaas customer identifier (required).
- `BillingType` (`BillingType`) — tag ``json:"billingType"``: BillingType is the payment method, typically [BillingTypeCreditCard] (required).
- `Value` (`Money`) — tag ``json:"value"``: Value is the recurring amount in BRL (required).
- `NextDueDate` (`Date`) — tag ``json:"nextDueDate"``: NextDueDate is the first due date in YYYY-MM-DD (required).
- `Cycle` (`SubscriptionCycle`) — tag ``json:"cycle"``: Cycle is the billing cycle (required).
- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description is the subscription description.
- `EndDate` (`*Date`) — tag ``json:"endDate,omitempty"``: EndDate limits the subscription to stop after this date.
- `MaxPayments` (`*int`) — tag ``json:"maxPayments,omitempty"``: MaxPayments limits the total number of generated charges.
- `ExternalReference` (`*string`) — tag ``json:"externalReference,omitempty"``: ExternalReference is the caller's external identifier.
- `Discount` (`*PaymentDiscount`) — tag ``json:"discount,omitempty"``: Discount configures early-payment discount rules.
- `Interest` (`*PaymentInterest`) — tag ``json:"interest,omitempty"``: Interest configures monthly late-payment interest.
- `Fine` (`*PaymentFine`) — tag ``json:"fine,omitempty"``: Fine configures late-payment fine.
- `Split` (`[]SubscriptionSplitInput`) — tag ``json:"split,omitempty"``: Split configures split destinations.
- `Callback` (`*PaymentCallback`) — tag ``json:"callback,omitempty"``: Callback configures post-payment redirect behavior.
- `PixAutomaticAuthorizationMode` (`*string`) — tag ``json:"pixAutomaticAuthorizationMode,omitempty"``: PixAutomaticAuthorizationMode configures Pix Automático mode.
- `CreditCard` (`*CreditCard`) — tag ``json:"creditCard,omitempty"``: CreditCard holds raw credit card details when not using CreditCardToken.
- `CreditCardHolderInfo` (`*CreditCardHolderInfo`) — tag ``json:"creditCardHolderInfo,omitempty"``: CreditCardHolderInfo holds cardholder details when not using CreditCardToken.
- `CreditCardToken` (`*string`) — tag ``json:"creditCardToken,omitempty"``: CreditCardToken charges a previously tokenized credit card.
- `RemoteIP` (`string`) — tag ``json:"remoteIp"``: RemoteIP is the customer IP address (required).

**Métodos:**

```go
func (SubscriptionCreateWithCreditCard) Format(f fmt.State, _ rune)
```

- **Parâmetros:** `f fmt.State`, `_ rune`

Format redacts sensitive card, token, and holder fields for all fmt verbs.

```go
func (SubscriptionCreateWithCreditCard) GoString() string
```

- **Retornos:** `string`

GoString redacts sensitive card, token, and holder fields in %#v formatting.

```go
func (SubscriptionCreateWithCreditCard) LogValue() slog.Value
```

- **Retornos:** `slog.Value`

LogValue redacts sensitive card, token, and holder fields in slog output.

```go
func (SubscriptionCreateWithCreditCard) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON redacts sensitive card, token, and holder fields outside the SDK.

```go
func (SubscriptionCreateWithCreditCard) String() string
```

- **Retornos:** `string`

String redacts sensitive card, token, and holder fields.

#### `type SubscriptionCycle` (named)

```go
type SubscriptionCycle string
```

SubscriptionCycle identifies the billing recurrence interval for a
subscription or payment link.

#### `type SubscriptionDeleteResult` (struct)

```go
type SubscriptionDeleteResult struct {
	// ID is the unique identifier of the deleted resource.
	ID string `json:"id"`
	// Deleted reports whether the resource was removed.
	Deleted bool `json:"deleted"`
}
```

SubscriptionDeleteResult holds the confirmation returned when deleting a
subscription or its invoice settings.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the unique identifier of the deleted resource.
- `Deleted` (`bool`) — tag ``json:"deleted"``: Deleted reports whether the resource was removed.

#### `type SubscriptionInvoice` (struct)

```go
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
```

SubscriptionInvoice represents a fiscal invoice returned by
GET /v3/subscriptions/{id}/invoices.

**Campos:**

- `Object` (`string`) — tag ``json:"object"``: Object is the Asaas resource type ("invoice").
- `ID` (`string`) — tag ``json:"id"``: ID is the unique invoice identifier.
- `Status` (`InvoiceStatus`) — tag ``json:"status"``: Status is the current fiscal invoice status.
- `Customer` (`string`) — tag ``json:"customer"``: Customer is the customer identifier.
- `Payment` (`string`) — tag ``json:"payment"``: Payment is the associated payment identifier.
- `Installment` (`string`) — tag ``json:"installment"``: Installment is the associated installment identifier, if any.
- `Type` (`string`) — tag ``json:"type"``: Type is the invoice type.
- `StatusDescription` (`string`) — tag ``json:"statusDescription"``: StatusDescription is a human-readable status message.
- `ServiceDescription` (`string`) — tag ``json:"serviceDescription"``: ServiceDescription is the description of the billed service.
- `PDFURL` (`string`) — tag ``json:"pdfUrl"``: PDFURL is the URL to download the invoice PDF.
- `XMLURL` (`string`) — tag ``json:"xmlUrl"``: XMLURL is the URL to download the invoice XML.
- `RPSSerie` (`string`) — tag ``json:"rpsSerie"``: RPSSerie is the RPS series identifier.
- `RPSNumber` (`string`) — tag ``json:"rpsNumber"``: RPSNumber is the RPS sequential number.
- `Number` (`string`) — tag ``json:"number"``: Number is the authorized fiscal invoice number.
- `ValidationCode` (`string`) — tag ``json:"validationCode"``: ValidationCode is the municipal verification code.
- `Value` (`Money`) — tag ``json:"value"``: Value is the invoice gross amount in BRL.
- `Deductions` (`*Money`) — tag ``json:"deductions"``: Deductions is the deductions amount in BRL.
- `EffectiveDate` (`Date`) — tag ``json:"effectiveDate"``: EffectiveDate is the effective issuance date (YYYY-MM-DD).
- `Observations` (`string`) — tag ``json:"observations"``: Observations holds notes printed on the invoice.
- `EstimatedTaxesDescription` (`string`) — tag ``json:"estimatedTaxesDescription"``: EstimatedTaxesDescription describes estimated taxes.
- `ExternalReference` (`string`) — tag ``json:"externalReference"``: ExternalReference is the caller's external identifier.
- `MunicipalServiceID` (`string`) — tag ``json:"municipalServiceId"``: MunicipalServiceID is the municipal service identifier.
- `MunicipalServiceCode` (`string`) — tag ``json:"municipalServiceCode"``: MunicipalServiceCode is the municipal service code.
- `MunicipalServiceName` (`string`) — tag ``json:"municipalServiceName"``: MunicipalServiceName is the municipal service name.
- `Taxes` (`*SubscriptionInvoiceTaxes`) — tag ``json:"taxes"``: Taxes holds the tax breakdown for the invoice.

#### `type SubscriptionInvoiceSettings` (struct)

```go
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
```

SubscriptionInvoiceSettings represents automatic fiscal invoice settings
configured for a subscription.

**Campos:**

- `MunicipalServiceID` (`string`) — tag ``json:"municipalServiceId,omitempty"``: MunicipalServiceID is the Asaas municipal service identifier.
- `MunicipalServiceCode` (`string`) — tag ``json:"municipalServiceCode,omitempty"``: MunicipalServiceCode is the municipal service code.
- `MunicipalServiceName` (`string`) — tag ``json:"municipalServiceName,omitempty"``: MunicipalServiceName is the municipal service description.
- `Deductions` (`*Money`) — tag ``json:"deductions,omitempty"``: Deductions is the deductions amount in BRL.
- `EffectiveDatePeriod` (`string`) — tag ``json:"effectiveDatePeriod,omitempty"``: EffectiveDatePeriod controls when the invoice is issued on create/update.
- `InvoiceCreationPeriod` (`string`) — tag ``json:"invoiceCreationPeriod,omitempty"``: InvoiceCreationPeriod reports the configured issuance period on get.
- `DaysBeforeDueDate` (`*int`) — tag ``json:"daysBeforeDueDate,omitempty"``: DaysBeforeDueDate sets how many days before due date to issue the invoice.
- `ReceivedOnly` (`*bool`) — tag ``json:"receivedOnly,omitempty"``: ReceivedOnly issues invoices only after payment is received when true.
- `Observations` (`*string`) — tag ``json:"observations,omitempty"``: Observations holds notes printed on generated invoices.
- `UpdatePayment` (`*bool`) — tag ``json:"updatePayment,omitempty"``: UpdatePayment updates existing pending payments when true on create.
- `Taxes` (`*SubscriptionInvoiceTaxes`) — tag ``json:"taxes,omitempty"``: Taxes configures the invoice tax rates.

#### `type SubscriptionInvoiceSettingsCreate` (struct)

```go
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
```

SubscriptionInvoiceSettingsCreate holds parameters for
POST /v3/subscriptions/{id}/invoiceSettings.

**Campos:**

- `MunicipalServiceID` (`string`) — tag ``json:"municipalServiceId,omitempty"``: MunicipalServiceID is the Asaas municipal service identifier.
- `MunicipalServiceCode` (`string`) — tag ``json:"municipalServiceCode,omitempty"``: MunicipalServiceCode is the municipal service code.
- `MunicipalServiceName` (`string`) — tag ``json:"municipalServiceName,omitempty"``: MunicipalServiceName is the municipal service description.
- `Deductions` (`*Money`) — tag ``json:"deductions,omitempty"``: Deductions is the deductions amount in BRL.
- `EffectiveDatePeriod` (`string`) — tag ``json:"effectiveDatePeriod,omitempty"``: EffectiveDatePeriod controls when the invoice is issued.
- `DaysBeforeDueDate` (`*int`) — tag ``json:"daysBeforeDueDate,omitempty"``: DaysBeforeDueDate sets how many days before due date to issue the invoice.
- `ReceivedOnly` (`*bool`) — tag ``json:"receivedOnly,omitempty"``: ReceivedOnly issues invoices only after payment is received when true.
- `Observations` (`*string`) — tag ``json:"observations,omitempty"``: Observations holds notes printed on generated invoices.
- `UpdatePayment` (`*bool`) — tag ``json:"updatePayment,omitempty"``: UpdatePayment updates existing pending payments when true.
- `Taxes` (`*SubscriptionInvoiceTaxesInput`) — tag ``json:"taxes,omitempty"``: Taxes configures the invoice tax rates.

#### `type SubscriptionInvoiceSettingsUpdate` (struct)

```go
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
```

SubscriptionInvoiceSettingsUpdate holds parameters for
PUT /v3/subscriptions/{id}/invoiceSettings.

**Campos:**

- `Deductions` (`*Money`) — tag ``json:"deductions,omitempty"``: Deductions is the deductions amount in BRL.
- `EffectiveDatePeriod` (`string`) — tag ``json:"effectiveDatePeriod,omitempty"``: EffectiveDatePeriod controls when the invoice is issued. Although the
- `DaysBeforeDueDate` (`*int`) — tag ``json:"daysBeforeDueDate,omitempty"``: DaysBeforeDueDate sets how many days before due date to issue the invoice.
- `ReceivedOnly` (`*bool`) — tag ``json:"receivedOnly,omitempty"``: ReceivedOnly issues invoices only after payment is received when true.
- `Observations` (`*string`) — tag ``json:"observations,omitempty"``: Observations holds notes printed on generated invoices.
- `Taxes` (`*SubscriptionInvoiceTaxesInput`) — tag ``json:"taxes,omitempty"``: Taxes configures the invoice tax rates.

#### `type SubscriptionInvoiceTaxes` (struct)

```go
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
```

SubscriptionInvoiceTaxes configures or reports tax rates for automatic
subscription invoice issuance and standalone fiscal invoices. Rate fields
use [Decimal] to preserve exact percentages with more than two decimal places.

**Campos:**

- `RetainISS` (`bool`) — tag ``json:"retainIss"``: RetainISS reports whether ISS is retained by the customer.
- `ISS` (`Decimal`) — tag ``json:"iss"``: ISS is the municipal service tax percentage.
- `COFINS` (`Decimal`) — tag ``json:"cofins"``: COFINS is the COFINS tax percentage.
- `CSLL` (`Decimal`) — tag ``json:"csll"``: CSLL is the CSLL tax percentage.
- `INSS` (`Decimal`) — tag ``json:"inss"``: INSS is the INSS tax percentage.
- `IR` (`Decimal`) — tag ``json:"ir"``: IR is the income tax retention percentage.
- `PIS` (`Decimal`) — tag ``json:"pis"``: PIS is the PIS tax percentage.
- `CBS` (`*Decimal`) — tag ``json:"cbs,omitempty"``: CBS is the CBS tax percentage, when returned.
- `CBSValue` (`*Money`) — tag ``json:"cbsValue,omitempty"``: CBSValue is the CBS amount in BRL, when returned.
- `MunicipalIBS` (`*Decimal`) — tag ``json:"municipalIbs,omitempty"``: MunicipalIBS is the municipal IBS tax percentage, when returned.
- `MunicipalIBSValue` (`*Money`) — tag ``json:"municipalIbsValue,omitempty"``: MunicipalIBSValue is the municipal IBS amount in BRL, when returned.
- `StateIBS` (`*Decimal`) — tag ``json:"stateIbs,omitempty"``: StateIBS is the state IBS tax percentage, when returned.
- `StateIBSValue` (`*Money`) — tag ``json:"stateIbsValue,omitempty"``: StateIBSValue is the state IBS amount in BRL, when returned.
- `NBSCode` (`*string`) — tag ``json:"nbsCode,omitempty"``: NBSCode is the optional NBS service code.
- `FederalServiceTaxCode` (`*string`) — tag ``json:"federalServiceTaxCode,omitempty"``: FederalServiceTaxCode is the optional federal service tax code.
- `OperationCofins` (`*Decimal`) — tag ``json:"operationCofins,omitempty"``: OperationCofins is the operation-level COFINS percentage.
- `OperationIndicatorCode` (`*string`) — tag ``json:"operationIndicatorCode,omitempty"``: OperationIndicatorCode is the fiscal operation indicator code.
- `OperationPis` (`*Decimal`) — tag ``json:"operationPis,omitempty"``: OperationPis is the operation-level PIS percentage.
- `OperationTypeCode` (`*int`) — tag ``json:"operationTypeCode,omitempty"``: OperationTypeCode is the numeric operation type code.
- `PisCofinsRetentionType` (`*string`) — tag ``json:"pisCofinsRetentionType,omitempty"``: PisCofinsRetentionType is the PIS/COFINS retention type code.
- `PisCofinsTaxStatus` (`*string`) — tag ``json:"pisCofinsTaxStatus,omitempty"``: PisCofinsTaxStatus is the PIS/COFINS tax status code.
- `RealEstateInfo` (`*InvoiceRealEstateInfo`) — tag ``json:"realEstateInfo,omitempty"``: RealEstateInfo holds optional real-estate fiscal metadata.
- `TaxClassificationCode` (`*string`) — tag ``json:"taxClassificationCode,omitempty"``: TaxClassificationCode is the fiscal tax classification code.
- `TaxSituationCode` (`*string`) — tag ``json:"taxSituationCode,omitempty"``: TaxSituationCode is the fiscal tax situation code.
- `EstimatedTaxInfo` (`*InvoiceEstimatedTaxInfo`) — tag ``json:"estimatedTaxInfo,omitempty"``: EstimatedTaxInfo holds IBPT estimated tax breakdown on responses.
- `ReferencedInvoiceAccessKeyList` (`[]string`) — tag ``json:"referencedInvoiceAccessKeyList,omitempty"``: ReferencedInvoiceAccessKeyList lists referenced NF-e access keys on responses.

#### `type SubscriptionInvoiceTaxesInput` (struct)

```go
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
```

SubscriptionInvoiceTaxesInput configures tax rates when creating or updating
subscription invoice settings (excludes response-only IBS/CBS/IBPT fields).

**Campos:**

- `RetainISS` (`bool`) — tag ``json:"retainIss"``: RetainISS reports whether ISS is retained by the customer.
- `ISS` (`Decimal`) — tag ``json:"iss"``: ISS is the municipal service tax percentage.
- `COFINS` (`Decimal`) — tag ``json:"cofins"``: COFINS is the COFINS tax percentage.
- `CSLL` (`Decimal`) — tag ``json:"csll"``: CSLL is the CSLL tax percentage.
- `INSS` (`Decimal`) — tag ``json:"inss"``: INSS is the INSS tax percentage.
- `IR` (`Decimal`) — tag ``json:"ir"``: IR is the income tax retention percentage.
- `PIS` (`Decimal`) — tag ``json:"pis"``: PIS is the PIS tax percentage.
- `NBSCode` (`*string`) — tag ``json:"nbsCode,omitempty"``: NBSCode is the optional NBS service code.
- `FederalServiceTaxCode` (`*string`) — tag ``json:"federalServiceTaxCode,omitempty"``: FederalServiceTaxCode is the optional federal service tax code.
- `OperationCofins` (`*Decimal`) — tag ``json:"operationCofins,omitempty"``: OperationCofins is the operation-level COFINS percentage.
- `OperationIndicatorCode` (`*string`) — tag ``json:"operationIndicatorCode,omitempty"``: OperationIndicatorCode is the fiscal operation indicator code.
- `OperationPis` (`*Decimal`) — tag ``json:"operationPis,omitempty"``: OperationPis is the operation-level PIS percentage.
- `OperationTypeCode` (`*int`) — tag ``json:"operationTypeCode,omitempty"``: OperationTypeCode is the numeric operation type code.
- `PisCofinsRetentionType` (`*string`) — tag ``json:"pisCofinsRetentionType,omitempty"``: PisCofinsRetentionType is the PIS/COFINS retention type code.
- `PisCofinsTaxStatus` (`*string`) — tag ``json:"pisCofinsTaxStatus,omitempty"``: PisCofinsTaxStatus is the PIS/COFINS tax status code.
- `RealEstateInfo` (`*InvoiceRealEstateInfo`) — tag ``json:"realEstateInfo,omitempty"``: RealEstateInfo holds optional real-estate fiscal metadata.
- `TaxClassificationCode` (`*string`) — tag ``json:"taxClassificationCode,omitempty"``: TaxClassificationCode is the fiscal tax classification code.
- `TaxSituationCode` (`*string`) — tag ``json:"taxSituationCode,omitempty"``: TaxSituationCode is the fiscal tax situation code.

#### `type SubscriptionListInvoicesOptions` (struct)

```go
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
```

SubscriptionListInvoicesOptions configures pagination and filters for
GET /v3/subscriptions/{id}/invoices.

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions holds pagination parameters.
- `EffectiveDateFrom` (`Date`): EffectiveDateFrom filters by effectiveDate[ge].
- `EffectiveDateTo` (`Date`): EffectiveDateTo filters by effectiveDate[le].
- `ExternalReference` (`string`): ExternalReference filters by caller external reference.
- `Status` (`InvoiceStatus`): Status filters by fiscal invoice status.
- `Customer` (`string`): Customer filters by customer identifier.

#### `type SubscriptionListOptions` (struct)

```go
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
```

SubscriptionListOptions configures pagination and filters for listing
subscriptions (GET /v3/subscriptions).

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions holds pagination parameters (Limit, Offset, MaxPages).
- `Customer` (`string`): Customer filters by customer identifier.
- `CustomerGroupName` (`string`): CustomerGroupName filters by customer group name.
- `BillingType` (`BillingType`): BillingType filters by payment method.
- `Status` (`SubscriptionStatus`): Status filters by subscription status.
- `DeletedOnly` (`*bool`): DeletedOnly returns only deleted subscriptions when true.
- `IncludeDeleted` (`*bool`): IncludeDeleted includes deleted subscriptions when true.
- `ExternalReference` (`string`): ExternalReference filters by caller external reference.
- `Order` (`string`): Order sets sort direction ("asc" or "desc").
- `Sort` (`string`): Sort sets the field to sort by.

#### `type SubscriptionListPaymentsOptions` (struct)

```go
type SubscriptionListPaymentsOptions struct {
	// ListOptions holds pagination parameters.
	ListOptions
	// Status filters generated payments by status.
	Status PaymentStatus
}
```

SubscriptionListPaymentsOptions configures pagination and status filtering
for GET /v3/subscriptions/{id}/payments.

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions holds pagination parameters.
- `Status` (`PaymentStatus`): Status filters generated payments by status.

#### `type SubscriptionPaymentBookOptions` (struct)

```go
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
```

SubscriptionPaymentBookOptions configures month, year, sorting, and download
limits for GET /v3/subscriptions/{id}/paymentBook.

**Campos:**

- `Month` (`int`): Month filters the payment book start month (1 to 12).
- `Year` (`int`): Year filters the payment book year (e.g. 2026).
- `Sort` (`string`): Sort sets the field to sort by.
- `Order` (`string`): Order sets the sort direction ("asc" or "desc").
- `Download` (`DownloadOptions`): Download configures maximum download size and overwrite behavior.

#### `type SubscriptionSplit` (struct)

```go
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
```

SubscriptionSplit reports a split rule attached to a subscription response.

**Campos:**

- `WalletID` (`string`) — tag ``json:"walletId"``: WalletID is the destination Asaas wallet identifier.
- `FixedValue` (`*Money`) — tag ``json:"fixedValue,omitempty"``: FixedValue is the fixed BRL split amount per generated payment.
- `PercentualValue` (`*Decimal`) — tag ``json:"percentualValue,omitempty"``: PercentualValue is the percentage split rate per generated payment.
- `ExternalReference` (`*string`) — tag ``json:"externalReference,omitempty"``: ExternalReference is the caller's external identifier for the split.
- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description is a free-form note about the split.
- `Status` (`string`) — tag ``json:"status,omitempty"``: Status is the split status returned by the API.
- `DisabledReason` (`string`) — tag ``json:"disabledReason,omitempty"``: DisabledReason explains why the split was disabled, if applicable.

#### `type SubscriptionSplitInput` (struct)

```go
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
```

SubscriptionSplitInput configures a split rule when creating or updating a
subscription (without response-only Status and DisabledReason fields).

**Campos:**

- `WalletID` (`string`) — tag ``json:"walletId"``: WalletID is the destination Asaas wallet identifier (required on write).
- `FixedValue` (`*Money`) — tag ``json:"fixedValue,omitempty"``: FixedValue is the fixed BRL split amount per generated payment.
- `PercentualValue` (`*Decimal`) — tag ``json:"percentualValue,omitempty"``: PercentualValue is the percentage split rate per generated payment.
- `ExternalReference` (`*string`) — tag ``json:"externalReference,omitempty"``: ExternalReference is the caller's external identifier for the split.
- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description is a free-form note about the split.

#### `type SubscriptionStatus` (named)

```go
type SubscriptionStatus string
```

SubscriptionStatus identifies the lifecycle state of an Asaas subscription.

#### `type SubscriptionUpdate` (struct)

```go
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
```

SubscriptionUpdate holds fields to modify on an existing subscription
(PUT /v3/subscriptions/{id}).

**Campos:**

- `BillingType` (`*BillingType`) — tag ``json:"billingType,omitempty"``: BillingType updates the payment method when non-nil.
- `Status` (`*SubscriptionStatus`) — tag ``json:"status,omitempty"``: Status updates the subscription status when non-nil.
- `NextDueDate` (`*Date`) — tag ``json:"nextDueDate,omitempty"``: NextDueDate updates the next due date when non-nil.
- `Discount` (`*PaymentDiscount`) — tag ``json:"discount,omitempty"``: Discount updates discount rules when non-nil.
- `Interest` (`*PaymentInterest`) — tag ``json:"interest,omitempty"``: Interest updates monthly interest when non-nil.
- `Fine` (`*PaymentFine`) — tag ``json:"fine,omitempty"``: Fine updates late-payment fine when non-nil.
- `Cycle` (`*SubscriptionCycle`) — tag ``json:"cycle,omitempty"``: Cycle updates the recurrence cycle when non-nil.
- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description replaces the description when non-nil.
- `EndDate` (`*Date`) — tag ``json:"endDate,omitempty"``: EndDate updates the end date when non-nil.
- `UpdatePendingPayments` (`*bool`) — tag ``json:"updatePendingPayments,omitempty"``: UpdatePendingPayments also updates pending charges when true.
- `ExternalReference` (`*string`) — tag ``json:"externalReference,omitempty"``: ExternalReference replaces the external reference when non-nil.
- `Split` (`[]SubscriptionSplitInput`) — tag ``json:"split,omitempty"``: Split replaces split rules when non-nil.
- `Callback` (`*PaymentCallback`) — tag ``json:"callback,omitempty"``: Callback updates callback settings when non-nil.

#### `type SubscriptionUpdateCreditCard` (struct)

```go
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
```

SubscriptionUpdateCreditCard holds parameters for updating the credit card on
an existing subscription (POST /v3/subscriptions/{id}/updateCreditCard).
Formatting, logging, and public JSON marshaling redact all sensitive data.

**Campos:**

- `CreditCard` (`*CreditCard`) — tag ``json:"creditCard,omitempty"``: CreditCard holds raw credit card details when not using CreditCardToken.
- `CreditCardHolderInfo` (`*CreditCardHolderInfo`) — tag ``json:"creditCardHolderInfo,omitempty"``: CreditCardHolderInfo holds cardholder billing details when not using CreditCardToken.
- `CreditCardToken` (`*string`) — tag ``json:"creditCardToken,omitempty"``: CreditCardToken uses a previously tokenized credit card.
- `RemoteIP` (`string`) — tag ``json:"remoteIp"``: RemoteIP is the customer IP address (required).

**Métodos:**

```go
func (SubscriptionUpdateCreditCard) Format(f fmt.State, _ rune)
```

- **Parâmetros:** `f fmt.State`, `_ rune`

Format redacts sensitive card, token, and holder fields for all fmt verbs.

```go
func (SubscriptionUpdateCreditCard) GoString() string
```

- **Retornos:** `string`

GoString redacts sensitive card, token, and holder fields in %#v formatting.

```go
func (SubscriptionUpdateCreditCard) LogValue() slog.Value
```

- **Retornos:** `slog.Value`

LogValue redacts sensitive card, token, and holder fields in slog output.

```go
func (SubscriptionUpdateCreditCard) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON redacts sensitive card, token, and holder fields outside the SDK.

```go
func (SubscriptionUpdateCreditCard) String() string
```

- **Retornos:** `string`

String redacts sensitive card, token, and holder fields.

#### `type SubscriptionsService` (struct)

```go
type SubscriptionsService struct {
	// client is the parent [Client] used to execute HTTP requests.
	client *Client
}
```

SubscriptionsService provides operations on Asaas subscriptions
(/v3/subscriptions). It is safe for concurrent use.

**Métodos:**

```go
func (s *SubscriptionsService) All(ctx context.Context, opts SubscriptionListOptions) iter.Seq2[Subscription, error]
```

- **Parâmetros:** `ctx context.Context`, `opts SubscriptionListOptions`
- **Retornos:** `iter.Seq2[Subscription, error]`

All returns a lazy [iter.Seq2] iterator over all [Subscription] resources
matching opts.

```go
func (s *SubscriptionsService) AllInvoices(ctx context.Context, id string, opts SubscriptionListInvoicesOptions) iter.Seq2[SubscriptionInvoice, error]
```

- **Parâmetros:** `ctx context.Context`, `id string`, `opts SubscriptionListInvoicesOptions`
- **Retornos:** `iter.Seq2[SubscriptionInvoice, error]`

AllInvoices returns a lazy [iter.Seq2] iterator over all fiscal invoices for
subscription id.

```go
func (s *SubscriptionsService) AllPayments(ctx context.Context, id string, opts SubscriptionListPaymentsOptions) iter.Seq2[Payment, error]
```

- **Parâmetros:** `ctx context.Context`, `id string`, `opts SubscriptionListPaymentsOptions`
- **Retornos:** `iter.Seq2[Payment, error]`

AllPayments returns a lazy [iter.Seq2] iterator over all [Payment] charges
generated by subscription id.

```go
func (s *SubscriptionsService) Create(ctx context.Context, in SubscriptionCreate) (Subscription, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SubscriptionCreate`
- **Retornos:** `Subscription`, `*Response`, `error`

Create creates a new subscription (POST /v3/subscriptions). Create is never
retried automatically.

```go
func (s *SubscriptionsService) CreateInvoiceSettings(ctx context.Context, id string, in SubscriptionInvoiceSettingsCreate) (SubscriptionInvoiceSettings, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `in SubscriptionInvoiceSettingsCreate`
- **Retornos:** `SubscriptionInvoiceSettings`, `*Response`, `error`

CreateInvoiceSettings creates automatic invoice configuration for
subscription id (POST /v3/subscriptions/{id}/invoiceSettings). It is never
retried automatically.

```go
func (s *SubscriptionsService) CreateWithCreditCard(ctx context.Context, in SubscriptionCreateWithCreditCard) (Subscription, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SubscriptionCreateWithCreditCard`
- **Retornos:** `Subscription`, `*Response`, `error`

CreateWithCreditCard creates a credit card subscription
(POST /v3/subscriptions/). It is never retried automatically.

```go
func (s *SubscriptionsService) Delete(ctx context.Context, id string) (SubscriptionDeleteResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `SubscriptionDeleteResult`, `*Response`, `error`

Delete removes an existing subscription (DELETE /v3/subscriptions/{id}). It
is never retried automatically.

```go
func (s *SubscriptionsService) DeleteInvoiceSettings(ctx context.Context, id string) (SubscriptionDeleteResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `SubscriptionDeleteResult`, `*Response`, `error`

DeleteInvoiceSettings removes automatic invoice configuration from
subscription id (DELETE /v3/subscriptions/{id}/invoiceSettings). It is never
retried automatically.

```go
func (s *SubscriptionsService) Get(ctx context.Context, id string) (Subscription, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `Subscription`, `*Response`, `error`

Get retrieves a single [Subscription] by id (GET /v3/subscriptions/{id}).

```go
func (s *SubscriptionsService) GetInvoiceSettings(ctx context.Context, id string) (SubscriptionInvoiceSettings, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `SubscriptionInvoiceSettings`, `*Response`, `error`

GetInvoiceSettings retrieves automatic invoice configuration for
subscription id (GET /v3/subscriptions/{id}/invoiceSettings).

```go
func (s *SubscriptionsService) List(ctx context.Context, opts SubscriptionListOptions) (Page[Subscription], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts SubscriptionListOptions`
- **Retornos:** `Page[Subscription]`, `*Response`, `error`

List retrieves a [Page] of [Subscription] resources (GET /v3/subscriptions).

```go
func (s *SubscriptionsService) ListInvoices(ctx context.Context, id string, opts SubscriptionListInvoicesOptions) (Page[SubscriptionInvoice], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `opts SubscriptionListInvoicesOptions`
- **Retornos:** `Page[SubscriptionInvoice]`, `*Response`, `error`

ListInvoices retrieves a [Page] of fiscal invoices for subscription id
(GET /v3/subscriptions/{id}/invoices).

```go
func (s *SubscriptionsService) ListPayments(ctx context.Context, id string, opts SubscriptionListPaymentsOptions) (Page[Payment], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `opts SubscriptionListPaymentsOptions`
- **Retornos:** `Page[Payment]`, `*Response`, `error`

ListPayments retrieves a [Page] of [Payment] charges generated by
subscription id (GET /v3/subscriptions/{id}/payments).

```go
func (s *SubscriptionsService) PaymentBook(ctx context.Context, id string, opts SubscriptionPaymentBookOptions, dst io.Writer) (DownloadMetadata, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `opts SubscriptionPaymentBookOptions`, `dst io.Writer`
- **Retornos:** `DownloadMetadata`, `*Response`, `error`

PaymentBook streams the subscription payment book PDF into dst
(GET /v3/subscriptions/{id}/paymentBook).

```go
func (s *SubscriptionsService) SavePaymentBook(ctx context.Context, id string, opts SubscriptionPaymentBookOptions, destPath string) (DownloadMetadata, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `opts SubscriptionPaymentBookOptions`, `destPath string`
- **Retornos:** `DownloadMetadata`, `*Response`, `error`

SavePaymentBook streams the subscription payment book PDF atomically into
destPath (GET /v3/subscriptions/{id}/paymentBook).

```go
func (s *SubscriptionsService) Update(ctx context.Context, id string, in SubscriptionUpdate) (Subscription, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `in SubscriptionUpdate`
- **Retornos:** `Subscription`, `*Response`, `error`

Update modifies an existing subscription (PUT /v3/subscriptions/{id}). It is
never retried automatically.

```go
func (s *SubscriptionsService) UpdateCreditCard(ctx context.Context, id string, in SubscriptionUpdateCreditCard) (Subscription, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `in SubscriptionUpdateCreditCard`
- **Retornos:** `Subscription`, `*Response`, `error`

UpdateCreditCard replaces the credit card attached to subscription id
(POST /v3/subscriptions/{id}/updateCreditCard). It is never retried
automatically.

```go
func (s *SubscriptionsService) UpdateInvoiceSettings(ctx context.Context, id string, in SubscriptionInvoiceSettingsUpdate) (SubscriptionInvoiceSettings, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `in SubscriptionInvoiceSettingsUpdate`
- **Retornos:** `SubscriptionInvoiceSettings`, `*Response`, `error`

UpdateInvoiceSettings updates automatic invoice configuration for
subscription id (PUT /v3/subscriptions/{id}/invoiceSettings). It is never
retried automatically.

#### `type Transfer` (struct)

```go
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
```

Transfer represents an Asaas bank, Pix, or internal transfer.

**Campos:**

- `Object` (`string`) — tag ``json:"object"``: Object is the Asaas resource type ("transfer").
- `ID` (`string`) — tag ``json:"id"``: ID is the unique transfer identifier.
- `Type` (`string`) — tag ``json:"type"``: Type is the transfer category ("BANK_ACCOUNT", "ASAAS_ACCOUNT").
- `DateCreated` (`Date`) — tag ``json:"dateCreated"``: DateCreated is the creation date (YYYY-MM-DD).
- `Value` (`Money`) — tag ``json:"value"``: Value is the transfer amount in BRL.
- `NetValue` (`*Money`) — tag ``json:"netValue"``: NetValue is the net transferred amount in BRL.
- `Status` (`TransferStatus`) — tag ``json:"status"``: Status is the current transfer status.
- `TransferFee` (`*Money`) — tag ``json:"transferFee"``: TransferFee is the transfer fee in BRL.
- `EffectiveDate` (`Date`) — tag ``json:"effectiveDate"``: EffectiveDate is the settlement date (YYYY-MM-DD).
- `ScheduleDate` (`Date`) — tag ``json:"scheduleDate"``: ScheduleDate is the scheduled execution date (YYYY-MM-DD).
- `EndToEndIdentifier` (`string`) — tag ``json:"endToEndIdentifier"``: EndToEndIdentifier is the Bacen E2E identifier, when Pix.
- `Authorized` (`bool`) — tag ``json:"authorized"``: Authorized reports whether the transfer was authorized.
- `FailReason` (`string`) — tag ``json:"failReason"``: FailReason explains why the transfer failed, if any.
- `BankAccount` (`*TransferBankAccount`) — tag ``json:"bankAccount"``: BankAccount holds destination bank account details (external transfers).
- `Account` (`*TransferInternalAccount`) — tag ``json:"account"``: Account holds destination Asaas account details (internal transfers).
- `WalletID` (`string`) — tag ``json:"walletId"``: WalletID is the destination Asaas wallet ID (internal transfers).
- `TransactionReceiptURL` (`string`) — tag ``json:"transactionReceiptUrl"``: TransactionReceiptURL is the receipt URL.
- `OperationType` (`TransferType`) — tag ``json:"operationType"``: OperationType is the transfer rail (PIX, TED, INTERNAL).
- `Description` (`string`) — tag ``json:"description"``: Description is the transfer description.
- `Recurring` (`string`) — tag ``json:"recurring"``: Recurring is the recurring transfer identifier, if any.
- `ExternalReference` (`string`) — tag ``json:"externalReference"``: ExternalReference is the caller's external identifier.
- `IsAutomaticTransfer` (`bool`) — tag ``json:"isAutomaticTransfer"``: IsAutomaticTransfer reports whether this was an automatic sweep.

#### `type TransferBank` (struct)

```go
type TransferBank struct {
	// Code is the COMPE bank code (e.g. "001").
	Code string `json:"code"`
	// Name is the bank name, when returned.
	Name string `json:"name,omitempty"`
	// ISPB is the institution ISPB code, when returned.
	ISPB string `json:"ispb,omitempty"`
}
```

TransferBank identifies a destination financial institution on responses.

**Campos:**

- `Code` (`string`) — tag ``json:"code"``: Code is the COMPE bank code (e.g. "001").
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the bank name, when returned.
- `ISPB` (`string`) — tag ``json:"ispb,omitempty"``: ISPB is the institution ISPB code, when returned.

#### `type TransferBankAccount` (struct)

```go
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
```

TransferBankAccount holds destination bank account or Pix key details on a
transfer response. Formatting and logging redact account numbers, documents,
and Pix keys.

**Campos:**

- `Bank` (`*TransferBank`) — tag ``json:"bank"``: Bank holds bank identification details.
- `AccountName` (`string`) — tag ``json:"accountName"``: AccountName is the saved account nickname.
- `OwnerName` (`string`) — tag ``json:"ownerName"``: OwnerName is the account holder name.
- `CPFCNPJ` (`string`) — tag ``json:"cpfCnpj"``: CPFCNPJ is the account holder CPF or CNPJ.
- `Agency` (`string`) — tag ``json:"agency"``: Agency is the bank branch number.
- `AgencyDigit` (`string`) — tag ``json:"agencyDigit"``: AgencyDigit is the optional branch check digit.
- `Account` (`string`) — tag ``json:"account"``: Account is the bank account number.
- `AccountDigit` (`string`) — tag ``json:"accountDigit"``: AccountDigit is the account check digit.
- `PixAddressKey` (`string`) — tag ``json:"pixAddressKey"``: PixAddressKey is the destination Pix key, when applicable.

**Métodos:**

```go
func (TransferBankAccount) Format(f fmt.State, _ rune)
```

- **Parâmetros:** `f fmt.State`, `_ rune`

Format redacts bank account and owner details for all fmt verbs.

```go
func (TransferBankAccount) GoString() string
```

- **Retornos:** `string`

GoString redacts bank account and owner details in %#v formatting.

```go
func (TransferBankAccount) LogValue() slog.Value
```

- **Retornos:** `slog.Value`

LogValue redacts bank account and owner details in slog output.

```go
func (TransferBankAccount) String() string
```

- **Retornos:** `string`

String redacts bank account and owner details.

#### `type TransferBankAccountRequest` (struct)

```go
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
```

TransferBankAccountRequest specifies destination bank account details when
creating a TED/Pix transfer. Formatting, logging, and public JSON marshaling
redact account numbers and holder PII.

**Campos:**

- `Bank` (`*TransferBankInput`) — tag ``json:"bank,omitempty"``: Bank specifies the bank code.
- `AccountName` (`*string`) — tag ``json:"accountName,omitempty"``: AccountName is an optional nickname for the account.
- `OwnerName` (`string`) — tag ``json:"ownerName"``: OwnerName is the account holder full name (required).
- `OwnerBirthDate` (`*Date`) — tag ``json:"ownerBirthDate,omitempty"``: OwnerBirthDate is the holder birth date (YYYY-MM-DD).
- `CPFCNPJ` (`string`) — tag ``json:"cpfCnpj"``: CPFCNPJ is the account holder CPF or CNPJ (required).
- `Agency` (`string`) — tag ``json:"agency"``: Agency is the branch number without check digit (required).
- `Account` (`string`) — tag ``json:"account"``: Account is the account number without check digit (required).
- `AccountDigit` (`string`) — tag ``json:"accountDigit"``: AccountDigit is the account check digit (required).
- `BankAccountType` (`*BankAccountType`) — tag ``json:"bankAccountType,omitempty"``: BankAccountType selects CONTA_CORRENTE or CONTA_POUPANCA.
- `ISPB` (`*string`) — tag ``json:"ispb,omitempty"``: ISPB identifies the institution by ISPB instead of COMPE code.

**Métodos:**

```go
func (TransferBankAccountRequest) Format(f fmt.State, _ rune)
```

- **Parâmetros:** `f fmt.State`, `_ rune`

Format redacts bank account details for all fmt verbs.

```go
func (TransferBankAccountRequest) GoString() string
```

- **Retornos:** `string`

GoString redacts bank account details in %#v formatting.

```go
func (TransferBankAccountRequest) LogValue() slog.Value
```

- **Retornos:** `slog.Value`

LogValue redacts bank account details in slog output.

```go
func (TransferBankAccountRequest) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON redacts bank account details outside the SDK.

```go
func (TransferBankAccountRequest) String() string
```

- **Retornos:** `string`

String redacts bank account details.

#### `type TransferBankInput` (struct)

```go
type TransferBankInput struct {
	// Code is the COMPE bank code (e.g. "001").
	Code string `json:"code"`
}
```

TransferBankInput identifies a destination bank on transfer creation
requests (only the COMPE bank code is accepted on write).

**Campos:**

- `Code` (`string`) — tag ``json:"code"``: Code is the COMPE bank code (e.g. "001").

#### `type TransferCreate` (struct)

```go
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
```

TransferCreate holds parameters for transferring funds to an external bank
account or Pix key (POST /v3/transfers). Formatting, logging, and public
JSON marshaling redact bank accounts and Pix keys.

**Campos:**

- `Value` (`Money`) — tag ``json:"value"``: Value is the transfer amount in BRL (required).
- `BankAccount` (`*TransferBankAccountRequest`) — tag ``json:"bankAccount,omitempty"``: BankAccount specifies a destination bank account.
- `OperationType` (`*TransferType`) — tag ``json:"operationType,omitempty"``: OperationType selects PIX or TED.
- `PixAddressKey` (`*string`) — tag ``json:"pixAddressKey,omitempty"``: PixAddressKey specifies a destination Pix key.
- `PixAddressKeyType` (`*PixKeyType`) — tag ``json:"pixAddressKeyType,omitempty"``: PixAddressKeyType specifies the type of PixAddressKey.
- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description is an optional transfer note.
- `ScheduleDate` (`*Date`) — tag ``json:"scheduleDate,omitempty"``: ScheduleDate schedules the transfer for a future date (YYYY-MM-DD).
- `ExternalReference` (`*string`) — tag ``json:"externalReference,omitempty"``: ExternalReference is the caller's external identifier.
- `Recurring` (`*TransferRecurring`) — tag ``json:"recurring,omitempty"``: Recurring configures a recurring transfer schedule.

**Métodos:**

```go
func (TransferCreate) Format(f fmt.State, _ rune)
```

- **Parâmetros:** `f fmt.State`, `_ rune`

Format redacts bank accounts and Pix keys for all fmt verbs.

```go
func (TransferCreate) GoString() string
```

- **Retornos:** `string`

GoString redacts bank accounts and Pix keys in %#v formatting.

```go
func (TransferCreate) LogValue() slog.Value
```

- **Retornos:** `slog.Value`

LogValue redacts bank accounts and Pix keys in slog output.

```go
func (TransferCreate) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON redacts bank accounts and Pix keys outside the SDK.

```go
func (TransferCreate) String() string
```

- **Retornos:** `string`

String redacts bank accounts and Pix keys.

#### `type TransferInternalAccount` (struct)

```go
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
```

TransferInternalAccount holds destination Asaas account details on an
internal transfer response. Formatting and logging redact account and
document fields.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the recipient name.
- `CPFCNPJ` (`string`) — tag ``json:"cpfCnpj"``: CPFCNPJ is the recipient CPF or CNPJ.
- `Agency` (`string`) — tag ``json:"agency"``: Agency is the Asaas agency number.
- `Account` (`string`) — tag ``json:"account"``: Account is the Asaas account number.
- `AccountDigit` (`string`) — tag ``json:"accountDigit"``: AccountDigit is the account check digit.

**Métodos:**

```go
func (TransferInternalAccount) Format(f fmt.State, _ rune)
```

- **Parâmetros:** `f fmt.State`, `_ rune`

Format redacts recipient account details for all fmt verbs.

```go
func (TransferInternalAccount) GoString() string
```

- **Retornos:** `string`

GoString redacts recipient account details in %#v formatting.

```go
func (TransferInternalAccount) LogValue() slog.Value
```

- **Retornos:** `slog.Value`

LogValue redacts recipient account details in slog output.

```go
func (TransferInternalAccount) String() string
```

- **Retornos:** `string`

String redacts recipient account details.

#### `type TransferInternalCreate` (struct)

```go
type TransferInternalCreate struct {
	// Value is the transfer amount in BRL (required).
	Value Money `json:"value"`
	// WalletID is the destination Asaas wallet identifier (required).
	WalletID string `json:"walletId"`
	// ExternalReference is the caller's external identifier.
	ExternalReference *string `json:"externalReference,omitempty"`
}
```

TransferInternalCreate holds parameters for transferring funds to another
Asaas account by walletId (POST /v3/transfers/).

**Campos:**

- `Value` (`Money`) — tag ``json:"value"``: Value is the transfer amount in BRL (required).
- `WalletID` (`string`) — tag ``json:"walletId"``: WalletID is the destination Asaas wallet identifier (required).
- `ExternalReference` (`*string`) — tag ``json:"externalReference,omitempty"``: ExternalReference is the caller's external identifier.

#### `type TransferListOptions` (struct)

```go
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
```

TransferListOptions configures pagination and date-range filters for listing
transfers (GET /v3/transfers).

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions holds pagination parameters.
- `DateCreatedFrom` (`Date`): DateCreatedFrom filters by dateCreated[ge].
- `DateCreatedTo` (`Date`): DateCreatedTo filters by dateCreated[le].
- `TransferDateFrom` (`Date`): TransferDateFrom filters by transferDate[ge].
- `TransferDateTo` (`Date`): TransferDateTo filters by transferDate[le].
- `Type` (`string`): Type filters by transfer type.

#### `type TransferRecurring` (struct)

```go
type TransferRecurring struct {
	// Frequency is the recurrence interval (e.g. "MONTHLY", "WEEKLY").
	Frequency string `json:"frequency,omitempty"`
	// Quantity is the number of repetitions.
	Quantity *int `json:"quantity,omitempty"`
}
```

TransferRecurring configures a recurring schedule on a transfer.

**Campos:**

- `Frequency` (`string`) — tag ``json:"frequency,omitempty"``: Frequency is the recurrence interval (e.g. "MONTHLY", "WEEKLY").
- `Quantity` (`*int`) — tag ``json:"quantity,omitempty"``: Quantity is the number of repetitions.

#### `type TransferStatus` (named)

```go
type TransferStatus string
```

TransferStatus identifies the lifecycle state of a transfer.

#### `type TransferType` (named)

```go
type TransferType string
```

TransferType identifies the rail used for a bank or Pix transfer.

#### `type TransfersService` (struct)

```go
type TransfersService struct {
	// client is the parent [Client] used to execute HTTP requests.
	client *Client
}
```

TransfersService provides operations on Asaas bank, Pix, and internal
transfers (/v3/transfers). It is safe for concurrent use.

**Métodos:**

```go
func (s *TransfersService) All(ctx context.Context, opts TransferListOptions) iter.Seq2[Transfer, error]
```

- **Parâmetros:** `ctx context.Context`, `opts TransferListOptions`
- **Retornos:** `iter.Seq2[Transfer, error]`

All returns a lazy [iter.Seq2] iterator over all [Transfer] resources
matching opts.

```go
func (s *TransfersService) Cancel(ctx context.Context, id string) (Transfer, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `Transfer`, `*Response`, `error`

Cancel cancels a pending or scheduled transfer
(DELETE /v3/transfers/{id}/cancel). It is never retried automatically.

```go
func (s *TransfersService) Create(ctx context.Context, in TransferCreate) (Transfer, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in TransferCreate`
- **Retornos:** `Transfer`, `*Response`, `error`

Create initiates an external bank or Pix transfer (POST /v3/transfers).
Because this operation moves money, it is never retried automatically on 5xx
or dropped connections.

```go
func (s *TransfersService) CreateInternal(ctx context.Context, in TransferInternalCreate) (Transfer, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in TransferInternalCreate`
- **Retornos:** `Transfer`, `*Response`, `error`

CreateInternal initiates a transfer to another Asaas account
(POST /v3/transfers/). Because this operation moves money, it is never
retried automatically on 5xx or dropped connections.

```go
func (s *TransfersService) Get(ctx context.Context, id string) (Transfer, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `Transfer`, `*Response`, `error`

Get retrieves a single [Transfer] by id (GET /v3/transfers/{id}).

```go
func (s *TransfersService) List(ctx context.Context, opts TransferListOptions) (Page[Transfer], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts TransferListOptions`
- **Retornos:** `Page[Transfer]`, `*Response`, `error`

List retrieves a [Page] of [Transfer] resources (GET /v3/transfers).

#### `type UploadFile` (struct)

```go
type UploadFile struct {
	// FieldName is the multipart form field name (defaults to "file" when empty).
	FieldName string
	// FileName is the file name sent in Content-Disposition.
	FileName string
	// ContentType is the MIME type for the part. When empty, up to 512 bytes
	// are sniffed with [http.DetectContentType] without buffering the file.
	ContentType string
	// Size is the exact byte length of the file when known, or a negative value
	// (such as -1) when unknown. When every file has a known non-negative size,
	// the request sets an exact Content-Length.
	Size int64
	// Open opens a fresh stream for the file.
	Open func() (io.ReadCloser, error)
	// Reader is a single-use stream for the file when it cannot be reopened.
	Reader io.Reader
}
```

UploadFile represents one file part streamed in a multipart/form-data upload.

**Campos:**

- `FieldName` (`string`): FieldName is the multipart form field name (defaults to "file" when empty).
- `FileName` (`string`): FileName is the file name sent in Content-Disposition.
- `ContentType` (`string`): ContentType is the MIME type for the part. When empty, up to 512 bytes
- `Size` (`int64`): Size is the exact byte length of the file when known, or a negative value
- `Open` (`func() (io.ReadCloser, error)`): Open opens a fresh stream for the file.
- `Reader` (`io.Reader`): Reader is a single-use stream for the file when it cannot be reopened.

**Construtores:**

```go
func UploadFileFromBytes(fileName string, data []byte) UploadFile
```

- **Parâmetros:** `fileName string`, `data []byte`
- **Retornos:** `UploadFile`

UploadFileFromBytes constructs an [UploadFile] backed by a copy of data.

```go
func UploadFileFromPath(path string) (UploadFile, error)
```

- **Parâmetros:** `path string`
- **Retornos:** `UploadFile`, `error`

UploadFileFromPath constructs an [UploadFile] backed by a local file on disk.
It validates that path exists and is not a directory, recording its size so
the upload request can send an exact Content-Length.

```go
func UploadFileFromReader(fileName string, r io.Reader, size int64) UploadFile
```

- **Parâmetros:** `fileName string`, `r io.Reader`, `size int64`
- **Retornos:** `UploadFile`

UploadFileFromReader constructs a single-use [UploadFile] from an arbitrary
[io.Reader]. Pass size < 0 when the byte length is unknown.

#### `type Wallet` (struct)

```go
type Wallet struct {
	// Object is the Asaas resource type ("wallet").
	Object string `json:"object"`
	// ID is the unique wallet identifier.
	ID string `json:"id"`
}
```

Wallet represents an Asaas wallet returned by GET /v3/wallets/.

**Campos:**

- `Object` (`string`) — tag ``json:"object"``: Object is the Asaas resource type ("wallet").
- `ID` (`string`) — tag ``json:"id"``: ID is the unique wallet identifier.

#### `type WebhookConfig` (struct)

```go
type WebhookConfig struct {
	// ID is the unique webhook configuration identifier.
	ID string `json:"id"`
	// Name is the display name of the webhook.
	Name string `json:"name"`
	// URL is the destination HTTPS callback URL.
	URL string `json:"url"`
	// Email is the alert email notified on webhook failures.
	Email string `json:"email"`
	// Enabled reports whether the webhook is active.
	Enabled bool `json:"enabled"`
	// Interrupted reports whether the webhook delivery queue is paused.
	Interrupted bool `json:"interrupted"`
	// APIVersion is the Asaas API version for webhook payloads (e.g. 3).
	APIVersion int `json:"apiVersion"`
	// HasAuthToken reports whether an authentication token is configured.
	HasAuthToken bool `json:"hasAuthToken"`
	// SendType is SEQUENTIALLY or NON_SEQUENTIALLY.
	SendType WebhookSendType `json:"sendType"`
	// PenalizedRequestsCount is the number of penalized failed deliveries.
	PenalizedRequestsCount int `json:"penalizedRequestsCount"`
	// Events lists the subscribed webhook event types.
	Events []WebhookEventType `json:"events"`
}
```

WebhookConfig represents a configured Asaas webhook endpoint (/v3/webhooks).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the unique webhook configuration identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the display name of the webhook.
- `URL` (`string`) — tag ``json:"url"``: URL is the destination HTTPS callback URL.
- `Email` (`string`) — tag ``json:"email"``: Email is the alert email notified on webhook failures.
- `Enabled` (`bool`) — tag ``json:"enabled"``: Enabled reports whether the webhook is active.
- `Interrupted` (`bool`) — tag ``json:"interrupted"``: Interrupted reports whether the webhook delivery queue is paused.
- `APIVersion` (`int`) — tag ``json:"apiVersion"``: APIVersion is the Asaas API version for webhook payloads (e.g. 3).
- `HasAuthToken` (`bool`) — tag ``json:"hasAuthToken"``: HasAuthToken reports whether an authentication token is configured.
- `SendType` (`WebhookSendType`) — tag ``json:"sendType"``: SendType is SEQUENTIALLY or NON_SEQUENTIALLY.
- `PenalizedRequestsCount` (`int`) — tag ``json:"penalizedRequestsCount"``: PenalizedRequestsCount is the number of penalized failed deliveries.
- `Events` (`[]WebhookEventType`) — tag ``json:"events"``: Events lists the subscribed webhook event types.

#### `type WebhookConfigCreate` (struct)

```go
type WebhookConfigCreate struct {
	// Name is the webhook display name (required).
	Name string `json:"name"`
	// URL is the HTTPS endpoint URL (required).
	URL string `json:"url"`
	// Email is the alert email on failures (required).
	Email string `json:"email"`
	// Enabled activates the webhook when true (required).
	Enabled bool `json:"enabled"`
	// Interrupted pauses delivery when true (required).
	Interrupted bool `json:"interrupted"`
	// APIVersion sets the payload API version (e.g. 3).
	APIVersion *int `json:"apiVersion,omitempty"`
	// AuthToken sets the asaas-access-token header sent on deliveries ([Secret]).
	AuthToken Secret `json:"authToken,omitempty"`
	// SendType selects SEQUENTIALLY or NON_SEQUENTIALLY (required).
	SendType WebhookSendType `json:"sendType"`
	// Events lists the subscribed event types (required).
	Events []WebhookEventType `json:"events"`
}
```

WebhookConfigCreate holds parameters for creating a webhook configuration
(POST /v3/webhooks). AuthToken uses [Secret] so it is redacted in logs,
formatting, and public JSON marshaling, while the API receives its raw value
via [wireMarshaler].

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the webhook display name (required).
- `URL` (`string`) — tag ``json:"url"``: URL is the HTTPS endpoint URL (required).
- `Email` (`string`) — tag ``json:"email"``: Email is the alert email on failures (required).
- `Enabled` (`bool`) — tag ``json:"enabled"``: Enabled activates the webhook when true (required).
- `Interrupted` (`bool`) — tag ``json:"interrupted"``: Interrupted pauses delivery when true (required).
- `APIVersion` (`*int`) — tag ``json:"apiVersion,omitempty"``: APIVersion sets the payload API version (e.g. 3).
- `AuthToken` (`Secret`) — tag ``json:"authToken,omitempty"``: AuthToken sets the asaas-access-token header sent on deliveries ([Secret]).
- `SendType` (`WebhookSendType`) — tag ``json:"sendType"``: SendType selects SEQUENTIALLY or NON_SEQUENTIALLY (required).
- `Events` (`[]WebhookEventType`) — tag ``json:"events"``: Events lists the subscribed event types (required).

#### `type WebhookConfigDeleteResult` (struct)

```go
type WebhookConfigDeleteResult struct {
	// ID is the deleted webhook identifier.
	ID string `json:"id"`
	// Deleted reports whether the webhook was removed.
	Deleted bool `json:"deleted"`
}
```

WebhookConfigDeleteResult holds confirmation returned by DELETE /v3/webhooks/{id}.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the deleted webhook identifier.
- `Deleted` (`bool`) — tag ``json:"deleted"``: Deleted reports whether the webhook was removed.

#### `type WebhookConfigUpdate` (struct)

```go
type WebhookConfigUpdate struct {
	// Name replaces the webhook name when non-nil.
	Name *string `json:"name,omitempty"`
	// URL replaces the callback URL when non-nil.
	URL *string `json:"url,omitempty"`
	// Enabled toggles active status when non-nil.
	Enabled *bool `json:"enabled,omitempty"`
	// Interrupted toggles pause status when non-nil.
	Interrupted *bool `json:"interrupted,omitempty"`
	// AuthToken replaces the webhook auth token when non-zero ([Secret]).
	AuthToken Secret `json:"authToken,omitempty"`
	// SendType replaces the delivery mode when non-nil.
	SendType *WebhookSendType `json:"sendType,omitempty"`
	// Events replaces the subscribed events when non-nil.
	Events []WebhookEventType `json:"events,omitempty"`
}
```

WebhookConfigUpdate holds fields to modify on an existing webhook
configuration (PUT /v3/webhooks/{id}). AuthToken uses [Secret].

**Campos:**

- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name replaces the webhook name when non-nil.
- `URL` (`*string`) — tag ``json:"url,omitempty"``: URL replaces the callback URL when non-nil.
- `Enabled` (`*bool`) — tag ``json:"enabled,omitempty"``: Enabled toggles active status when non-nil.
- `Interrupted` (`*bool`) — tag ``json:"interrupted,omitempty"``: Interrupted toggles pause status when non-nil.
- `AuthToken` (`Secret`) — tag ``json:"authToken,omitempty"``: AuthToken replaces the webhook auth token when non-zero ([Secret]).
- `SendType` (`*WebhookSendType`) — tag ``json:"sendType,omitempty"``: SendType replaces the delivery mode when non-nil.
- `Events` (`[]WebhookEventType`) — tag ``json:"events,omitempty"``: Events replaces the subscribed events when non-nil.

#### `type WebhookEvent` (struct)

```go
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
```

WebhookEvent represents a decoded Asaas webhook delivery. Consumers should
persist [WebhookEvent.ID] with a unique key to discard duplicate deliveries
(Asaas delivers webhooks at-least-once). Resource-specific fields (such as
"payment", "transfer", or "subscription") are preserved in [WebhookEvent.Raw]
and can be decoded via the typed helper methods below or [WebhookEvent.DecodeField].
Unknown or future event types never fail decoding.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the unique event identifier used for consumer deduplication.
- `Event` (`WebhookEventType`) — tag ``json:"event"``: Event is the Asaas event name (for example [WebhookEventPaymentReceived]).
- `DateCreated` (`string`) — tag ``json:"dateCreated"``: DateCreated is the event creation timestamp reported by Asaas
- `AccountID` (`string`) — tag ``json:"accountId,omitempty"``: AccountID is the optional account identifier included in multi-account
- `Raw` (`json.RawMessage`) — tag ``json:"-"``: Raw holds a copy of the complete raw JSON payload so callers can decode

**Métodos:**

```go
func (e WebhookEvent) AccountStatus() (*MyAccountStatus, error)
```

- **Retornos:** `*MyAccountStatus`, `error`

AccountStatus decodes the "accountStatus" object from the webhook payload.

```go
func (e WebhookEvent) Anticipation() (*Anticipation, error)
```

- **Retornos:** `*Anticipation`, `error`

Anticipation decodes the "anticipation" object from the webhook payload.

```go
func (e WebhookEvent) Bill() (*Bill, error)
```

- **Retornos:** `*Bill`, `error`

Bill decodes the "bill" object from the webhook payload.

```go
func (e WebhookEvent) Checkout() (*CheckoutSession, error)
```

- **Retornos:** `*CheckoutSession`, `error`

Checkout decodes the "checkout" object from the webhook payload.

```go
func (e WebhookEvent) DecodeField(field string, dst any) error
```

- **Parâmetros:** `field string`, `dst any`
- **Retornos:** `error`

DecodeField decodes the named top-level JSON field from [WebhookEvent.Raw]
into dst. It returns [ErrWebhookPayloadMissing] when the field is absent or
null.

```go
func (e WebhookEvent) Invoice() (*Invoice, error)
```

- **Retornos:** `*Invoice`, `error`

Invoice decodes the "invoice" object from the webhook payload.

```go
func (e WebhookEvent) MobilePhoneRecharge() (*MobilePhoneRecharge, error)
```

- **Retornos:** `*MobilePhoneRecharge`, `error`

MobilePhoneRecharge decodes the "mobilePhoneRecharge" object from the webhook payload.

```go
func (e WebhookEvent) Payment() (*Payment, error)
```

- **Retornos:** `*Payment`, `error`

Payment decodes the "payment" object from the webhook payload.

```go
func (e WebhookEvent) PixAutomaticAuthorization() (*PixAutomaticAuthorization, error)
```

- **Retornos:** `*PixAutomaticAuthorization`, `error`

PixAutomaticAuthorization decodes the "pixAutomaticRecurringAuthorization"
object from the webhook payload.

```go
func (e WebhookEvent) PixAutomaticPaymentInstruction() (*PixAutomaticPaymentInstruction, error)
```

- **Retornos:** `*PixAutomaticPaymentInstruction`, `error`

PixAutomaticPaymentInstruction decodes the "pixAutomaticRecurringPaymentInstruction"
object from the webhook payload.

```go
func (e WebhookEvent) Subscription() (*Subscription, error)
```

- **Retornos:** `*Subscription`, `error`

Subscription decodes the "subscription" object from the webhook payload.

```go
func (e WebhookEvent) Transfer() (*Transfer, error)
```

- **Retornos:** `*Transfer`, `error`

Transfer decodes the "transfer" object from the webhook payload.

#### `type WebhookEventType` (named)

```go
type WebhookEventType string
```

WebhookEventType identifies an Asaas webhook event name. Callers may compare
against the documented constants below or handle unknown future event strings
without decoding errors.

#### `type WebhookOption` (named)

```go
type WebhookOption func(*WebhookVerifier) error
```

WebhookOption configures a [WebhookVerifier].

**Construtores:**

```go
func WithPreviousWebhookToken(previous Secret) WebhookOption
```

- **Parâmetros:** `previous Secret`
- **Retornos:** `WebhookOption`

WithPreviousWebhookToken configures a secondary token accepted alongside the
current token so callers can rotate Asaas webhook authTokens without
downtime.

```go
func WithWebhookMaxBodyBytes(n int64) WebhookOption
```

- **Parâmetros:** `n int64`
- **Retornos:** `WebhookOption`

WithWebhookMaxBodyBytes overrides [DefaultMaxWebhookBodyBytes] for payload
verification.

#### `type WebhookSendType` (named)

```go
type WebhookSendType string
```

WebhookSendType identifies whether webhook deliveries are sequential or
concurrent.

#### `type WebhookVerifier` (struct)

```go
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
```

WebhookVerifier validates the Asaas asaas-access-token webhook header in
constant time and decodes bounded JSON webhook payloads. Token comparison
runs over SHA-256 digests so the expected token length is never leaked.
Missing, empty, and wrong headers return [ErrInvalidWebhookToken]
identically. It is safe for concurrent use once constructed.

**Construtores:**

```go
func NewWebhookVerifier(current Secret, opts ...WebhookOption) (*WebhookVerifier, error)
```

- **Parâmetros:** `current Secret`, `opts ...WebhookOption`
- **Retornos:** `*WebhookVerifier`, `error`

NewWebhookVerifier constructs a [WebhookVerifier] that validates the
asaas-access-token header against current (and an optional previous token
via [WithPreviousWebhookToken]).

**Métodos:**

```go
func (v *WebhookVerifier) Parse(payload []byte, header http.Header) (WebhookEvent, error)
```

- **Parâmetros:** `payload []byte`, `header http.Header`
- **Retornos:** `WebhookEvent`, `error`

Parse verifies header, enforces the body size limit on payload, and decodes
payload into a [WebhookEvent].

```go
func (v *WebhookVerifier) ParseRequest(r *http.Request) (WebhookEvent, []byte, error)
```

- **Parâmetros:** `r *http.Request`
- **Retornos:** `WebhookEvent`, `[]byte`, `error`

ParseRequest verifies the asaas-access-token header on r before reading its
body with the configured byte limit, returning the decoded [WebhookEvent]
and raw payload bytes.

```go
func (v *WebhookVerifier) VerifyHeader(header http.Header) error
```

- **Parâmetros:** `header http.Header`
- **Retornos:** `error`

VerifyHeader validates the asaas-access-token header using constant-time
comparison over SHA-256 digests so token length is never leaked. Missing,
empty, and wrong headers all return [ErrInvalidWebhookToken] with the same
message.

#### `type WebhooksService` (struct)

```go
type WebhooksService struct {
	// client is the parent [Client] used to execute HTTP requests.
	client *Client
}
```

WebhooksService provides CRUD and backoff management for Asaas webhooks
(/v3/webhooks). It is safe for concurrent use.

**Métodos:**

```go
func (s *WebhooksService) All(ctx context.Context, opts ListOptions) iter.Seq2[WebhookConfig, error]
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `iter.Seq2[WebhookConfig, error]`

All returns a lazy [iter.Seq2] iterator over all [WebhookConfig] resources.

```go
func (s *WebhooksService) Create(ctx context.Context, in WebhookConfigCreate) (WebhookConfig, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in WebhookConfigCreate`
- **Retornos:** `WebhookConfig`, `*Response`, `error`

Create registers a new webhook configuration (POST /v3/webhooks). It is
never retried automatically.

```go
func (s *WebhooksService) Delete(ctx context.Context, id string) (WebhookConfigDeleteResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `WebhookConfigDeleteResult`, `*Response`, `error`

Delete removes a webhook configuration (DELETE /v3/webhooks/{id}). It is
never retried automatically.

```go
func (s *WebhooksService) Get(ctx context.Context, id string) (WebhookConfig, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `WebhookConfig`, `*Response`, `error`

Get retrieves a single [WebhookConfig] by id (GET /v3/webhooks/{id}).

```go
func (s *WebhooksService) List(ctx context.Context, opts ListOptions) (Page[WebhookConfig], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `Page[WebhookConfig]`, `*Response`, `error`

List retrieves a [Page] of [WebhookConfig] resources (GET /v3/webhooks).

```go
func (s *WebhooksService) RemoveBackoff(ctx context.Context, id string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `*Response`, `error`

RemoveBackoff clears delivery penalty backoff on webhook id
(POST /v3/webhooks/{id}/removeBackoff). It is never retried automatically.

```go
func (s *WebhooksService) Update(ctx context.Context, id string, in WebhookConfigUpdate) (WebhookConfig, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `in WebhookConfigUpdate`
- **Retornos:** `WebhookConfig`, `*Response`, `error`

Update modifies an existing webhook configuration (PUT /v3/webhooks/{id}).
It is never retried automatically.

## Pacote `asaastest`

```go
import "github.com/promovaweb/go-sdk/connectors/asaas/asaastest"
```

Package asaastest provides a deterministic in-memory fake Asaas HTTP server
and webhook test helpers so consumers of package asaas can write fast,
offline unit tests without touching the network or Asaas sandbox.

### Funções

```go
func WebhookHeaders(token string) http.Header
```

- **Parâmetros:** `token string`
- **Retornos:** `http.Header`

WebhookHeaders returns an [http.Header] carrying the Asaas static webhook
authentication token header (asaas-access-token) for use with
[asaas.WebhookVerifier].

```go
func WriteErrors(w http.ResponseWriter, statusCode int, items ...asaas.ErrorItem)
```

- **Parâmetros:** `w http.ResponseWriter`, `statusCode int`, `items ...asaas.ErrorItem`

WriteErrors writes a JSON multi-error response payload in the Asaas
{"errors":[...]} format with statusCode.

```go
func WriteRateLimitHeaders(w http.ResponseWriter, rl asaas.RateLimit)
```

- **Parâmetros:** `w http.ResponseWriter`, `rl asaas.RateLimit`

WriteRateLimitHeaders writes RateLimit-Limit, RateLimit-Remaining, and
RateLimit-Reset (in seconds) onto w.Header().

### Tipos

#### `type Option` (named)

```go
type Option func(*Server)
```

Option configures a fake [Server] constructed by [NewServer].

**Construtores:**

```go
func WithAPIKey(key string) Option
```

- **Parâmetros:** `key string`
- **Retornos:** `Option`

WithAPIKey configures the fake server to require the given access_token
header on every request, returning 401 Unauthorized when missing or wrong.

```go
func WithCustomers(customers ...asaas.Customer) Option
```

- **Parâmetros:** `customers ...asaas.Customer`
- **Retornos:** `Option`

WithCustomers seeds the fake server's in-memory customer store with initial
records.

```go
func WithNotifications(customerID string, notifications ...asaas.CustomerNotification) Option
```

- **Parâmetros:** `customerID string`, `notifications ...asaas.CustomerNotification`
- **Retornos:** `Option`

WithNotifications seeds the fake server's in-memory customer notification
store for customerID.

```go
func WithPayments(payments ...asaas.Payment) Option
```

- **Parâmetros:** `payments ...asaas.Payment`
- **Retornos:** `Option`

WithPayments seeds the fake server's in-memory payment store with initial
records.

```go
func WithRateLimit(rl asaas.RateLimit) Option
```

- **Parâmetros:** `rl asaas.RateLimit`
- **Retornos:** `Option`

WithRateLimit configures default RateLimit-* headers emitted on every
response served by [Server].

```go
func WithSubscriptions(subs ...asaas.Subscription) Option
```

- **Parâmetros:** `subs ...asaas.Subscription`
- **Retornos:** `Option`

WithSubscriptions seeds the fake server's in-memory subscription store.

```go
func WithTransfers(transfers ...asaas.Transfer) Option
```

- **Parâmetros:** `transfers ...asaas.Transfer`
- **Retornos:** `Option`

WithTransfers seeds the fake server's in-memory transfer store.

#### `type RecordedRequest` (struct)

```go
type RecordedRequest struct {
	// Method is the HTTP method sent by the client.
	Method string
	// Path is the request URL path.
	Path string
	// RawQuery is the encoded query string sent by the client.
	RawQuery string
	// Header is a cloned copy of the incoming HTTP headers.
	Header http.Header
	// Body is a copy of the raw request body bytes.
	Body []byte
}
```

RecordedRequest stores a snapshot of an HTTP request received by [Server].

**Campos:**

- `Method` (`string`): Method is the HTTP method sent by the client.
- `Path` (`string`): Path is the request URL path.
- `RawQuery` (`string`): RawQuery is the encoded query string sent by the client.
- `Header` (`http.Header`): Header is a cloned copy of the incoming HTTP headers.
- `Body` (`[]byte`): Body is a copy of the raw request body bytes.

#### `type Server` (struct)

```go
type Server struct {
	// httpServer is the underlying local httptest HTTP server.
	httpServer *httptest.Server
	// mu guards customers, notifications, nextID, requests, and custom handlers.
	mu sync.Mutex
	// apiKey is an optional expected access_token header value.
	apiKey string
	// rateLimit holds optional default RateLimit-* headers emitted on responses.
	rateLimit asaas.RateLimit
	// customers holds the in-memory customer records keyed by ID.
	customers map[string]asaas.Customer
	// payments holds the in-memory payment records keyed by ID.
	payments map[string]asaas.Payment
	// subscriptions holds the in-memory subscription records keyed by ID.
	subscriptions map[string]asaas.Subscription
	// transfers holds the in-memory transfer records keyed by ID.
	transfers map[string]asaas.Transfer
	// notifications holds in-memory notification rules keyed by customer ID.
	notifications map[string][]asaas.CustomerNotification
	// nextID generates unique resource IDs for Create requests.
	nextID int
	// requests records every incoming request in arrival order.
	requests []RecordedRequest
	// customMux routes custom handlers registered via [Server.Handle].
	customMux *http.ServeMux
	// hasCustom reports whether at least one custom handler was registered.
	hasCustom bool
}
```

Server is an in-memory fake Asaas API server backed by [httptest.Server].
It is safe for concurrent use and automatically closes via t.Cleanup.

**Construtores:**

```go
func NewServer(t testing.TB, opts ...Option) *Server
```

- **Parâmetros:** `t testing.TB`, `opts ...Option`
- **Retornos:** `*Server`

NewServer starts a local fake Asaas API server at /v3 and registers
t.Cleanup to shut it down when the test finishes.

**Métodos:**

```go
func (s *Server) Client(opts ...asaas.Option) (*asaas.Client, error)
```

- **Parâmetros:** `opts ...asaas.Option`
- **Retornos:** `*asaas.Client`, `error`

Client constructs an [*asaas.Client] pointed at this fake server with
retries disabled by default so tests stay fast and deterministic. Callers
may override any option via opts.

```go
func (s *Server) Handle(pattern string, handler http.Handler)
```

- **Parâmetros:** `pattern string`, `handler http.Handler`

Handle registers a custom [http.Handler] for pattern on the fake server,
taking precedence over the default in-memory routes.

```go
func (s *Server) Requests() []RecordedRequest
```

- **Retornos:** `[]RecordedRequest`

Requests returns a deep copy of all requests received by the fake server so
far.

```go
func (s *Server) URL() string
```

- **Retornos:** `string`

URL returns the base URL of the fake server including the /v3 prefix.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/asaas/examples/basic"
```

Command basic demonstrates creating, retrieving, updating, listing,
deleting, and restoring an Asaas customer using the SDK.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/asaas/examples/webhook"
```

Command webhook demonstrates receiving and verifying Asaas webhook events
authenticated with the asaas-access-token header.

