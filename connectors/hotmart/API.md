# Referência Completa de API — `github.com/promovaweb/go-sdk/connectors/hotmart`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 5 pacote(s), 175 tipo(s), 37 função(ões), 150 método(s), 7 constante(s), 13 variável(is)

## Pacote `hotmart`

```go
import "github.com/promovaweb/go-sdk/connectors/hotmart"
```

Package hotmart provides a Go client for the Hotmart Developers HTTP API and
Webhooks v2.0.0.

The package uses only the Go standard library (zero external dependencies)
and covers the documented REST/GraphQL endpoints and Webhook v2.0.0 events.

# Authentication and Environments

Hotmart uses OAuth 2.0 client credentials against
https://api-sec-vlc.hotmart.com/security/oauth/token, sending both the
Authorization Basic header and query parameters. Credentials are wrapped in
[Secret] and never appear in errors, logs, or redirects. Production
([Production]) and Sandbox ([Sandbox]) require separate credentials created
in the Hotmart Developers panel. An external bearer token can also be used
via [BearerAuth].

# Write Safety

Write operations (POST, PUT, PATCH, DELETE) never retry automatically and
never follow HTTP redirects. Operations that move money or notify buyers and
subscribers carry explicit warnings in their method comments. When a write
returns a 2xx status with an unreadable or truncated body, the SDK returns
[*WriteResponseError] matching [ErrWriteResponseUnreadable] along with the
[*Response] metadata so callers do not blindly retry.

# Webhooks

[VerifyWebhook], [ParseWebhook], and [ParseWebhookRequest] validate the
X-HOTMART-HOTTOK header in constant time and enforce a maximum payload size.
Hotmart does not cryptographically sign webhook bodies; use [WebhookEvent.ID]
for deduplication.

### Constantes

- `DefaultMaxWebhookBytes` (`int64`) = `1 << 20`: DefaultMaxWebhookBytes is the default maximum size accepted for webhook
- `DefaultTokenURL` = `"https://api-sec-vlc.hotmart.com/security/oauth/token"`: DefaultTokenURL is the Hotmart OAuth 2.0 token endpoint URL shared by
- `DefaultWebhookHeader` = `"X-HOTMART-HOTTOK"`: DefaultWebhookHeader is the HTTP header carrying Hotmart's shared webhook
- `Version` = `"0.2.2"`: Version is the semantic version of the hotmart module.

### Variáveis e Erros

- `ErrBadRequest`: ErrBadRequest matches HTTP 400 Bad Request responses.
- `ErrConflict`: ErrConflict matches HTTP 409 Conflict responses.
- `ErrForbidden`: ErrForbidden matches HTTP 403 Forbidden responses.
- `ErrInvalidWebhookToken`: ErrInvalidWebhookToken is returned by [VerifyWebhook], [ParseWebhook], and
- `ErrMissingCredentials`: ErrMissingCredentials is returned by [NewClientFromEnv] when neither
- `ErrNotFound`: ErrNotFound matches HTTP 404 Not Found responses.
- `ErrRateLimited`: ErrRateLimited matches HTTP 429 Too Many Requests responses.
- `ErrResponseTooLarge`: ErrResponseTooLarge is returned when a response body exceeds the configured
- `ErrSecondsTimestamp`: ErrSecondsTimestamp is returned when a millisecond filter receives a value
- `ErrServer`: ErrServer matches HTTP 5xx server error responses.
- `ErrUnauthorized`: ErrUnauthorized matches HTTP 401 Unauthorized responses.
- `ErrWebhookPayloadTooLarge`: ErrWebhookPayloadTooLarge is returned when a webhook payload exceeds the
- `ErrWriteResponseUnreadable`: ErrWriteResponseUnreadable is returned (wrapped in [*WriteResponseError])

### Funções

```go
func VerifyWebhook(header http.Header, hottok Secret, opts ...WebhookOption) error
```

- **Parâmetros:** `header http.Header`, `hottok Secret`, `opts ...WebhookOption`
- **Retornos:** `error`

VerifyWebhook validates the X-HOTMART-HOTTOK header against hottok using
constant-time comparison.

IMPORTANT: Hotmart webhooks do NOT sign the request body. This function
verifies only that the caller sent the expected shared Hottok token.

### Tipos

#### `type APIError` (struct)

```go
type APIError struct {
	// StatusCode is the HTTP status code returned by the server.
	StatusCode int
	// Code is the machine-readable error code parsed from the response body
	// (such as "invalid_token", "too_many_requests", or "internal_server_error").
	Code string
	// Message is the human-readable error message parsed from the response body
	// (Hotmart "error_description" or "message").
	Message string
	// ErrorURI is the documentation URL returned by Hotmart in "error_uri", if
	// any.
	ErrorURI string
	// Errors holds individual error items parsed from a multi-error response
	// payload, when present.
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

APIError represents an HTTP error response returned by the Hotmart API.

**Campos:**

- `StatusCode` (`int`): StatusCode is the HTTP status code returned by the server.
- `Code` (`string`): Code is the machine-readable error code parsed from the response body
- `Message` (`string`): Message is the human-readable error message parsed from the response body
- `ErrorURI` (`string`): ErrorURI is the documentation URL returned by Hotmart in "error_uri", if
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

#### `type AccountInfoGraphQLRequest` (struct)

```go
type AccountInfoGraphQLRequest struct {
	// Query is the GraphQL query document.
	Query string `json:"query"`
	// Variables holds optional GraphQL variables.
	Variables map[string]any `json:"variables,omitempty"`
}
```

AccountInfoGraphQLRequest holds a GraphQL query and optional variables for
[AccountsService.Info].

**Campos:**

- `Query` (`string`) — tag ``json:"query"``: Query is the GraphQL query document.
- `Variables` (`map[string]any`) — tag ``json:"variables,omitempty"``: Variables holds optional GraphQL variables.

#### `type AccountInfoGraphQLResponse` (struct)

```go
type AccountInfoGraphQLResponse struct {
	// Data holds the raw JSON GraphQL response data object, whose fields vary
	// with the submitted GraphQL query.
	Data json.RawMessage `json:"data,omitempty"`
	// Errors holds any GraphQL errors returned alongside the response.
	Errors []json.RawMessage `json:"errors,omitempty"`
}
```

AccountInfoGraphQLResponse holds the raw GraphQL data and errors returned by
POST /accounts/api/v1/info. Both fields are kept as raw JSON because the
response shape depends dynamically on the caller's GraphQL selection set:
https://developers.hotmart.com/docs/pt-BR/v1/account/get-account-info/

**Campos:**

- `Data` (`json.RawMessage`) — tag ``json:"data,omitempty"``: Data holds the raw JSON GraphQL response data object, whose fields vary
- `Errors` (`[]json.RawMessage`) — tag ``json:"errors,omitempty"``: Errors holds any GraphQL errors returned alongside the response.

#### `type AccountsService` (struct)

```go
type AccountsService struct {
	// client is the parent Hotmart API client.
	client *Client
}
```

AccountsService provides GraphQL account queries via POST /accounts/api/v1/info.

**Métodos:**

```go
func (s *AccountsService) Info(ctx context.Context, req AccountInfoGraphQLRequest) (AccountInfoGraphQLResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `req AccountInfoGraphQLRequest`
- **Retornos:** `AccountInfoGraphQLResponse`, `*Response`, `error`

Info executes a GraphQL account query via POST /accounts/api/v1/info.

Because this endpoint uses POST, it does not retry automatically and never
follows HTTP redirects.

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
func APIKeyHeader(name string, key Secret) Authenticator
```

- **Parâmetros:** `name string`, `key Secret`
- **Retornos:** `Authenticator`

APIKeyHeader returns an [Authenticator] that sends key in the named HTTP
request header.

```go
func APIKeyQuery(name string, key Secret) Authenticator
```

- **Parâmetros:** `name string`, `key Secret`
- **Retornos:** `Authenticator`

APIKeyQuery returns an [Authenticator] that attaches key as the named query
parameter on the request URL.

```go
func BasicAuth(user string, pass Secret) Authenticator
```

- **Parâmetros:** `user string`, `pass Secret`
- **Retornos:** `Authenticator`

BasicAuth returns an [Authenticator] that sets HTTP Basic authentication
credentials on the request.

```go
func BearerAuth(token Secret) Authenticator
```

- **Parâmetros:** `token Secret`
- **Retornos:** `Authenticator`

BearerAuth returns an [Authenticator] that sets the Authorization header to
"Bearer <token>".

```go
func TokenAuth(source TokenSource) Authenticator
```

- **Parâmetros:** `source TokenSource`
- **Retornos:** `Authenticator`

TokenAuth returns an [Authenticator] that fetches a bearer token from source
on each request attempt and invalidates revoked tokens on 401 responses when
supported by source.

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

#### `type CancelSubscriptionRequest` (struct)

```go
type CancelSubscriptionRequest struct {
	// SendMail controls whether Hotmart emails the subscriber about the
	// cancellation. Use a pointer to distinguish omitted from false.
	SendMail *bool `json:"send_mail,omitempty"`
}
```

CancelSubscriptionRequest configures [SubscriptionsService.Cancel].

**Campos:**

- `SendMail` (`*bool`) — tag ``json:"send_mail,omitempty"``: SendMail controls whether Hotmart emails the subscriber about the

#### `type CancelSubscriptionsBatchRequest` (struct)

```go
type CancelSubscriptionsBatchRequest struct {
	// SubscriberCodes is the list of subscriber codes to cancel.
	SubscriberCodes []string `json:"subscriber_code"`
	// SendMail controls whether Hotmart emails subscribers about the
	// cancellation.
	SendMail *bool `json:"send_mail,omitempty"`
}
```

CancelSubscriptionsBatchRequest configures
[SubscriptionsService.CancelBatch].

**Campos:**

- `SubscriberCodes` (`[]string`) — tag ``json:"subscriber_code"``: SubscriberCodes is the list of subscriber codes to cancel.
- `SendMail` (`*bool`) — tag ``json:"send_mail,omitempty"``: SendMail controls whether Hotmart emails subscribers about the

**Métodos:**

```go
func (r CancelSubscriptionsBatchRequest) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [CancelSubscriptionsBatchRequest] ensuring required array
fields marshal as [] instead of null without mutating the caller's value.

#### `type ChangeDueDayRequest` (struct)

```go
type ChangeDueDayRequest struct {
	// DueDay is the new day of the month for billing (1..31).
	DueDay int `json:"due_day"`
}
```

ChangeDueDayRequest configures [SubscriptionsService.ChangeDueDay].

**Campos:**

- `DueDay` (`int`) — tag ``json:"due_day"``: DueDay is the new day of the month for billing (1..31).

#### `type ChangeDueDayResponse` (struct)

```go
type ChangeDueDayResponse struct {
	// SubscriberCode is the subscriber code.
	SubscriberCode string `json:"subscriber_code"`
	// DueDay is the new billing day of the month.
	DueDay int `json:"due_day"`
	// DateNextCharge is the updated next charge timestamp (Unix ms).
	DateNextCharge EpochMillis `json:"date_next_charge"`
}
```

ChangeDueDayResponse represents the updated billing due day.

**Campos:**

- `SubscriberCode` (`string`) — tag ``json:"subscriber_code"``: SubscriberCode is the subscriber code.
- `DueDay` (`int`) — tag ``json:"due_day"``: DueDay is the new billing day of the month.
- `DateNextCharge` (`EpochMillis`) — tag ``json:"date_next_charge"``: DateNextCharge is the updated next charge timestamp (Unix ms).

#### `type ChargeByOfferRequest` (struct)

```go
type ChargeByOfferRequest struct {
	// PaymentToken is the tokenized customer payment instrument wrapped in [Secret].
	PaymentToken Secret `json:"-"`
	// OfferCode is the offer code to charge.
	OfferCode string `json:"offer_code"`
	// Installments is the optional installment count.
	Installments *int `json:"installments,omitempty"`
	// BuyerEmail is the optional buyer email address.
	BuyerEmail string `json:"buyer_email,omitempty"`
}
```

ChargeByOfferRequest configures [PaymentLinksService.ChargeByOffer].
PaymentToken is wrapped in [Secret] so printing, logging, or marshaling the
struct never exposes the payment authorization token.

**Campos:**

- `PaymentToken` (`Secret`) — tag ``json:"-"``: PaymentToken is the tokenized customer payment instrument wrapped in [Secret].
- `OfferCode` (`string`) — tag ``json:"offer_code"``: OfferCode is the offer code to charge.
- `Installments` (`*int`) — tag ``json:"installments,omitempty"``: Installments is the optional installment count.
- `BuyerEmail` (`string`) — tag ``json:"buyer_email,omitempty"``: BuyerEmail is the optional buyer email address.

#### `type ChargeByValueRequest` (struct)

```go
type ChargeByValueRequest struct {
	// PaymentToken is the tokenized customer payment instrument wrapped in [Secret].
	PaymentToken Secret `json:"-"`
	// ProductID is the numeric product ID.
	ProductID int64 `json:"product_id"`
	// Price is the exact monetary amount to charge.
	Price Money `json:"price"`
	// Installments is the optional installment count.
	Installments *int `json:"installments,omitempty"`
	// BuyerEmail is the optional buyer email address.
	BuyerEmail string `json:"buyer_email,omitempty"`
}
```

ChargeByValueRequest configures [PaymentLinksService.ChargeByValue].
PaymentToken is wrapped in [Secret] so printing, logging, or marshaling the
struct never exposes the payment authorization token.

**Campos:**

- `PaymentToken` (`Secret`) — tag ``json:"-"``: PaymentToken is the tokenized customer payment instrument wrapped in [Secret].
- `ProductID` (`int64`) — tag ``json:"product_id"``: ProductID is the numeric product ID.
- `Price` (`Money`) — tag ``json:"price"``: Price is the exact monetary amount to charge.
- `Installments` (`*int`) — tag ``json:"installments,omitempty"``: Installments is the optional installment count.
- `BuyerEmail` (`string`) — tag ``json:"buyer_email,omitempty"``: BuyerEmail is the optional buyer email address.

#### `type Client` (struct)

```go
type Client struct {
	// Sales provides operations on Hotmart sales, refunds, and billets.
	Sales *SalesService
	// Subscriptions provides operations on Hotmart subscriptions and plans.
	Subscriptions *SubscriptionsService
	// Negotiate provides installment negotiation operations.
	Negotiate *NegotiateService
	// PaymentLinks provides payment link and token charge operations.
	PaymentLinks *PaymentLinksService
	// Products provides operations on Hotmart products, offers, and plans.
	Products *ProductsService
	// Coupons provides operations on Hotmart discount coupons.
	Coupons *CouponsService
	// Club provides operations on Hotmart Club modules, pages, and students.
	Club *ClubService
	// Tickets provides operations on Hotmart event info and participants.
	Tickets *TicketsService
	// User provides operations on the authenticated user profile.
	User *UserService
	// Accounts provides GraphQL account queries.
	Accounts *AccountsService
	// PhysicalProducts provides partner operations on physical products and
	// shipments.
	PhysicalProducts *PhysicalProductsService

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
	// retry controls automatic retries for transient failures on read-only calls.
	retry RetryPolicy
	// logger receives Debug-level request logs when non-nil.
	logger *slog.Logger
	// maxResponseBytes limits the bytes read from any response body.
	maxResponseBytes int64
	// defaultSelect is an optional default "select" query value.
	defaultSelect string
	// now supplies the current time for logging and Retry-After calculations.
	now func() time.Time
}
```

Client is a safe-for-concurrent-use HTTP client for the Hotmart Developers
API.

**Campos:**

- `Sales` (`*SalesService`): Sales provides operations on Hotmart sales, refunds, and billets.
- `Subscriptions` (`*SubscriptionsService`): Subscriptions provides operations on Hotmart subscriptions and plans.
- `Negotiate` (`*NegotiateService`): Negotiate provides installment negotiation operations.
- `PaymentLinks` (`*PaymentLinksService`): PaymentLinks provides payment link and token charge operations.
- `Products` (`*ProductsService`): Products provides operations on Hotmart products, offers, and plans.
- `Coupons` (`*CouponsService`): Coupons provides operations on Hotmart discount coupons.
- `Club` (`*ClubService`): Club provides operations on Hotmart Club modules, pages, and students.
- `Tickets` (`*TicketsService`): Tickets provides operations on Hotmart event info and participants.
- `User` (`*UserService`): User provides operations on the authenticated user profile.
- `Accounts` (`*AccountsService`): Accounts provides GraphQL account queries.
- `PhysicalProducts` (`*PhysicalProductsService`): PhysicalProducts provides partner operations on physical products and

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

NewClientFromEnv constructs a [Client] configured from environment
variables:
  - HOTMART_CLIENT_ID and HOTMART_CLIENT_SECRET (with optional HOTMART_BASIC
    and HOTMART_TOKEN_URL) configure OAuth 2.0 [ClientCredentials];
  - HOTMART_ACCESS_TOKEN configures static [BearerAuth] when client
    credentials are not set;
  - HOTMART_ENVIRONMENT selects "production" or "sandbox";
  - HOTMART_BASE_URL overrides the API base URL;
  - HOTMART_TIMEOUT overrides the per-attempt timeout.

Explicit [Option] values passed in opts take precedence over environment
variables. It returns [ErrMissingCredentials] if no authentication is
configured by either the environment or opts.

#### `type ClientCredentialsConfig` (struct)

```go
type ClientCredentialsConfig struct {
	// TokenURL is the Hotmart OAuth 2.0 token endpoint URL. Defaults to
	// [DefaultTokenURL] when empty. It must use HTTPS (or HTTP only on loopback)
	// and must not contain userinfo, query, or fragment components.
	TokenURL string
	// ClientID is the Hotmart OAuth 2.0 client identifier.
	ClientID string
	// ClientSecret is the Hotmart OAuth 2.0 client secret wrapped in [Secret].
	ClientSecret Secret
	// Basic is the optional Base64 Basic token generated by the Hotmart panel.
	// When zero, it is computed as Base64(ClientID + ":" + ClientSecret).
	Basic Secret
	// HTTPClient is an optional HTTP client used for token requests. It is
	// copied before use and never mutated. Redirects are always disabled on
	// token requests so query credentials are never forwarded.
	HTTPClient *http.Client
	// Timeout is the maximum duration for each token endpoint request. Defaults
	// to 30 seconds when zero.
	Timeout time.Duration
	// ExpirySkew is how early before expiry a cached token is refreshed.
	// Defaults to 30 seconds when zero.
	ExpirySkew time.Duration
	// MaxResponseBytes caps the token response body size. Defaults to 1 MiB when
	// zero.
	MaxResponseBytes int64
	// Now returns the current time. Defaults to [time.Now] when nil.
	Now func() time.Time
}
```

ClientCredentialsConfig configures a Hotmart OAuth 2.0 client credentials
[TokenSource] created by [ClientCredentials]. Production and Sandbox require
separate credentials created in the Hotmart Developers panel.

**Campos:**

- `TokenURL` (`string`): TokenURL is the Hotmart OAuth 2.0 token endpoint URL. Defaults to
- `ClientID` (`string`): ClientID is the Hotmart OAuth 2.0 client identifier.
- `ClientSecret` (`Secret`): ClientSecret is the Hotmart OAuth 2.0 client secret wrapped in [Secret].
- `Basic` (`Secret`): Basic is the optional Base64 Basic token generated by the Hotmart panel.
- `HTTPClient` (`*http.Client`): HTTPClient is an optional HTTP client used for token requests. It is
- `Timeout` (`time.Duration`): Timeout is the maximum duration for each token endpoint request. Defaults
- `ExpirySkew` (`time.Duration`): ExpirySkew is how early before expiry a cached token is refreshed.
- `MaxResponseBytes` (`int64`): MaxResponseBytes caps the token response body size. Defaults to 1 MiB when
- `Now` (`func() time.Time`): Now returns the current time. Defaults to [time.Now] when nil.

#### `type ClubLessonProgress` (struct)

```go
type ClubLessonProgress struct {
	// PageID is the unique page/lesson identifier.
	PageID string `json:"page_id"`
	// PageName is the lesson title.
	PageName string `json:"page_name"`
	// ModuleName is the parent module title.
	ModuleName string `json:"module_name"`
	// IsModuleExtra reports whether the parent module is an extra module.
	IsModuleExtra bool `json:"is_module_extra"`
	// IsCompleted reports whether the student completed the lesson.
	IsCompleted bool `json:"is_completed"`
	// CompletedDate is when the lesson was completed (Unix ms).
	CompletedDate EpochMillis `json:"completed_date"`
}
```

ClubLessonProgress represents a student's completion state for a single
lesson.

**Campos:**

- `PageID` (`string`) — tag ``json:"page_id"``: PageID is the unique page/lesson identifier.
- `PageName` (`string`) — tag ``json:"page_name"``: PageName is the lesson title.
- `ModuleName` (`string`) — tag ``json:"module_name"``: ModuleName is the parent module title.
- `IsModuleExtra` (`bool`) — tag ``json:"is_module_extra"``: IsModuleExtra reports whether the parent module is an extra module.
- `IsCompleted` (`bool`) — tag ``json:"is_completed"``: IsCompleted reports whether the student completed the lesson.
- `CompletedDate` (`EpochMillis`) — tag ``json:"completed_date"``: CompletedDate is when the lesson was completed (Unix ms).

#### `type ClubModule` (struct)

```go
type ClubModule struct {
	// ModuleID is the unique module identifier.
	ModuleID string `json:"module_id"`
	// Name is the module title.
	Name string `json:"name"`
	// Sequence is the display order of the module.
	Sequence int `json:"sequence"`
	// IsExtra reports whether this is an extra module.
	IsExtra bool `json:"is_extra"`
	// IsExtraPaid reports whether this is a paid extra module.
	IsExtraPaid bool `json:"is_extra_paid"`
	// IsPublic reports whether the module is publicly visible.
	IsPublic bool `json:"is_public"`
	// Pages lists summary entries for pages inside the module.
	Pages []ClubPageSummary `json:"pages"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ClubModule represents a Hotmart Club module.

**Campos:**

- `ModuleID` (`string`) — tag ``json:"module_id"``: ModuleID is the unique module identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the module title.
- `Sequence` (`int`) — tag ``json:"sequence"``: Sequence is the display order of the module.
- `IsExtra` (`bool`) — tag ``json:"is_extra"``: IsExtra reports whether this is an extra module.
- `IsExtraPaid` (`bool`) — tag ``json:"is_extra_paid"``: IsExtraPaid reports whether this is a paid extra module.
- `IsPublic` (`bool`) — tag ``json:"is_public"``: IsPublic reports whether the module is publicly visible.
- `Pages` (`[]ClubPageSummary`) — tag ``json:"pages"``: Pages lists summary entries for pages inside the module.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (c ClubModule) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [ClubModule] fields merged with unknown fields preserved in Extra.

```go
func (c *ClubModule) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [ClubModule] fields and preserves unknown JSON keys in Extra.

#### `type ClubModulesOptions` (struct)

```go
type ClubModulesOptions struct {
	// Subdomain is the required Hotmart Club subdomain.
	Subdomain string
	// IsExtra optionally filters extra modules when non-nil.
	IsExtra *bool
	// Select is an optional comma-separated field list for Custom Response.
	Select string
}
```

ClubModulesOptions configures [ClubService.Modules].

**Campos:**

- `Subdomain` (`string`): Subdomain is the required Hotmart Club subdomain.
- `IsExtra` (`*bool`): IsExtra optionally filters extra modules when non-nil.
- `Select` (`string`): Select is an optional comma-separated field list for Custom Response.

#### `type ClubPageSummary` (struct)

```go
type ClubPageSummary struct {
	// PageID is the unique page identifier.
	PageID string `json:"page_id"`
	// Name is the page title.
	Name string `json:"name"`
	// Type is the page type (for example, CONTENT, QUIZ).
	Type string `json:"type"`
	// Published reports whether the page is published.
	Published bool `json:"published"`
}
```

ClubPageSummary summarizes a page inside a [ClubModule].

**Campos:**

- `PageID` (`string`) — tag ``json:"page_id"``: PageID is the unique page identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the page title.
- `Type` (`string`) — tag ``json:"type"``: Type is the page type (for example, CONTENT, QUIZ).
- `Published` (`bool`) — tag ``json:"published"``: Published reports whether the page is published.

#### `type ClubPageV1` (struct)

```go
type ClubPageV1 struct {
	// PageID is the unique page identifier.
	PageID string `json:"page_id"`
	// Name is the page title.
	Name string `json:"name"`
	// Type is the page type.
	Type string `json:"type"`
	// PageOrder is the display order of the page inside the module.
	PageOrder int `json:"page_order"`
	// Published reports whether the page is published.
	Published bool `json:"published"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ClubPageV1 represents a module page returned by the legacy v1 Club pages
endpoint. Hotmart recommends migrating to [ClubService.Pages] (v2).

**Campos:**

- `PageID` (`string`) — tag ``json:"page_id"``: PageID is the unique page identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the page title.
- `Type` (`string`) — tag ``json:"type"``: Type is the page type.
- `PageOrder` (`int`) — tag ``json:"page_order"``: PageOrder is the display order of the page inside the module.
- `Published` (`bool`) — tag ``json:"published"``: Published reports whether the page is published.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (c ClubPageV1) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [ClubPageV1] fields merged with unknown fields preserved in Extra.

```go
func (c *ClubPageV1) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [ClubPageV1] fields and preserves unknown JSON keys in Extra.

#### `type ClubPageV2` (struct)

```go
type ClubPageV2 struct {
	// PageID is the unique page identifier.
	PageID string `json:"page_id"`
	// Name is the page title.
	Name string `json:"name"`
	// Type is the page type.
	Type string `json:"type"`
	// PageOrder is the display order of the page inside the module.
	PageOrder int `json:"page_order"`
	// Published reports whether the page is published.
	Published bool `json:"published"`
	// HasMedia reports whether the page contains media attachments.
	HasMedia bool `json:"has_media"`
	// RatesAverage is the average student rating as an exact decimal.
	RatesAverage Decimal `json:"rates_average"`
	// TotalComments is the total number of comments on the page.
	TotalComments int `json:"total_comments"`
	// DripConfig preserves the raw class drip/scheduling configuration. Kept as
	// raw JSON because its structure varies by class scheduling mode and is not
	// formally fixed in the official documentation:
	// https://developers.hotmart.com/docs/pt-BR/v2/club/get-pages-club/
	DripConfig json.RawMessage `json:"drip_config,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ClubPageV2 represents a module page returned by the v2 Club pages endpoint.

**Campos:**

- `PageID` (`string`) — tag ``json:"page_id"``: PageID is the unique page identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the page title.
- `Type` (`string`) — tag ``json:"type"``: Type is the page type.
- `PageOrder` (`int`) — tag ``json:"page_order"``: PageOrder is the display order of the page inside the module.
- `Published` (`bool`) — tag ``json:"published"``: Published reports whether the page is published.
- `HasMedia` (`bool`) — tag ``json:"has_media"``: HasMedia reports whether the page contains media attachments.
- `RatesAverage` (`Decimal`) — tag ``json:"rates_average"``: RatesAverage is the average student rating as an exact decimal.
- `TotalComments` (`int`) — tag ``json:"total_comments"``: TotalComments is the total number of comments on the page.
- `DripConfig` (`json.RawMessage`) — tag ``json:"drip_config,omitempty"``: DripConfig preserves the raw class drip/scheduling configuration. Kept as
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (c ClubPageV2) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [ClubPageV2] fields merged with unknown fields preserved in Extra.

```go
func (c *ClubPageV2) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [ClubPageV2] fields and preserves unknown JSON keys in Extra.

#### `type ClubPagesOptions` (struct)

```go
type ClubPagesOptions struct {
	// Subdomain is the required Hotmart Club subdomain.
	Subdomain string
	// ProductID is the required numeric product ID.
	ProductID int64
	// Select is an optional comma-separated field list for Custom Response.
	Select string
}
```

ClubPagesOptions configures [ClubService.Pages] (v2).

**Campos:**

- `Subdomain` (`string`): Subdomain is the required Hotmart Club subdomain.
- `ProductID` (`int64`): ProductID is the required numeric product ID.
- `Select` (`string`): Select is an optional comma-separated field list for Custom Response.

#### `type ClubPagesV1Options` (struct)

```go
type ClubPagesV1Options struct {
	// Subdomain is the required Hotmart Club subdomain.
	Subdomain string
	// Select is an optional comma-separated field list for Custom Response.
	Select string
}
```

ClubPagesV1Options configures [ClubService.PagesV1].

**Campos:**

- `Subdomain` (`string`): Subdomain is the required Hotmart Club subdomain.
- `Select` (`string`): Select is an optional comma-separated field list for Custom Response.

#### `type ClubService` (struct)

```go
type ClubService struct {
	// client is the parent Hotmart API client.
	client *Client
}
```

ClubService provides operations on Hotmart Club (members area) modules,
pages, students, and lesson progress.

**Métodos:**

```go
func (s *ClubService) AllUsers(ctx context.Context, opts ClubUsersOptions) iter.Seq2[ClubUser, error]
```

- **Parâmetros:** `ctx context.Context`, `opts ClubUsersOptions`
- **Retornos:** `iter.Seq2[ClubUser, error]`

AllUsers iterates over all pages of Hotmart Club students.

```go
func (s *ClubService) Modules(ctx context.Context, opts ClubModulesOptions) ([]ClubModule, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ClubModulesOptions`
- **Retornos:** `[]ClubModule`, `*Response`, `error`

Modules lists modules for a Hotmart Club subdomain via
GET /club/api/v1/modules.

```go
func (s *ClubService) Pages(ctx context.Context, moduleID string, opts ClubPagesOptions) ([]ClubPageV2, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `moduleID string`, `opts ClubPagesOptions`
- **Retornos:** `[]ClubPageV2`, `*Response`, `error`

Pages lists pages for moduleID using the current v2 endpoint:
GET /club/api/v2/modules/{module_id}/pages.

```go
func (s *ClubService) PagesV1(ctx context.Context, moduleID string, opts ClubPagesV1Options) ([]ClubPageV1, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `moduleID string`, `opts ClubPagesV1Options`
- **Retornos:** `[]ClubPageV1`, `*Response`, `error`

PagesV1 lists pages for moduleID using the legacy v1 endpoint:
GET /club/api/v1/modules/{module_id}/pages. Hotmart recommends using
[ClubService.Pages] (v2) instead.

```go
func (s *ClubService) UserLessons(ctx context.Context, userID string, opts ClubUserLessonsOptions) (ClubUserLessonsResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `userID string`, `opts ClubUserLessonsOptions`
- **Retornos:** `ClubUserLessonsResponse`, `*Response`, `error`

UserLessons retrieves a student's lesson progress via
GET /club/api/v1/users/{user_id}/lessons.

```go
func (s *ClubService) Users(ctx context.Context, opts ClubUsersOptions) (Page[ClubUser], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ClubUsersOptions`
- **Retornos:** `Page[ClubUser]`, `*Response`, `error`

Users retrieves a page of Hotmart Club students via GET /club/api/v1/users.

#### `type ClubUser` (struct)

```go
type ClubUser struct {
	// UserID is the unique Club user identifier.
	UserID string `json:"user_id"`
	// Engagement is the student engagement level.
	Engagement string `json:"engagement"`
	// Name is the student's full name.
	Name string `json:"name"`
	// Email is the student's email address.
	Email string `json:"email"`
	// LastAccessDate is the timestamp of the student's last access (Unix ms).
	LastAccessDate EpochMillis `json:"last_access_date"`
	// Role is the user's role in the Club (for example, STUDENT, ADMIN).
	Role string `json:"role"`
	// FirstAccessDate is the timestamp of the student's first access (Unix ms).
	FirstAccessDate EpochMillis `json:"first_access_date"`
	// Locale is the student's locale.
	Locale string `json:"locale"`
	// Status is the enrollment status.
	Status string `json:"status"`
	// AccessCount is the number of times the student accessed the Club.
	AccessCount int `json:"access_count"`
	// PlusAccess indicates Club Plus access details, if any.
	PlusAccess string `json:"plus_access"`
	// Progress holds lesson completion counts and percentage.
	Progress ClubUserProgress `json:"progress"`
	// PurchaseDate is when the student purchased access (Unix ms).
	PurchaseDate EpochMillis `json:"purchase_date"`
	// ClassID is the class/cohort identifier.
	ClassID string `json:"class_id"`
	// Type is the enrollment type (for example, BUYER, FREE).
	Type string `json:"type"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ClubUser represents a student enrolled in a Hotmart Club subdomain.

**Campos:**

- `UserID` (`string`) — tag ``json:"user_id"``: UserID is the unique Club user identifier.
- `Engagement` (`string`) — tag ``json:"engagement"``: Engagement is the student engagement level.
- `Name` (`string`) — tag ``json:"name"``: Name is the student's full name.
- `Email` (`string`) — tag ``json:"email"``: Email is the student's email address.
- `LastAccessDate` (`EpochMillis`) — tag ``json:"last_access_date"``: LastAccessDate is the timestamp of the student's last access (Unix ms).
- `Role` (`string`) — tag ``json:"role"``: Role is the user's role in the Club (for example, STUDENT, ADMIN).
- `FirstAccessDate` (`EpochMillis`) — tag ``json:"first_access_date"``: FirstAccessDate is the timestamp of the student's first access (Unix ms).
- `Locale` (`string`) — tag ``json:"locale"``: Locale is the student's locale.
- `Status` (`string`) — tag ``json:"status"``: Status is the enrollment status.
- `AccessCount` (`int`) — tag ``json:"access_count"``: AccessCount is the number of times the student accessed the Club.
- `PlusAccess` (`string`) — tag ``json:"plus_access"``: PlusAccess indicates Club Plus access details, if any.
- `Progress` (`ClubUserProgress`) — tag ``json:"progress"``: Progress holds lesson completion counts and percentage.
- `PurchaseDate` (`EpochMillis`) — tag ``json:"purchase_date"``: PurchaseDate is when the student purchased access (Unix ms).
- `ClassID` (`string`) — tag ``json:"class_id"``: ClassID is the class/cohort identifier.
- `Type` (`string`) — tag ``json:"type"``: Type is the enrollment type (for example, BUYER, FREE).
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (c ClubUser) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [ClubUser] fields merged with unknown fields preserved in Extra.

```go
func (c *ClubUser) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [ClubUser] fields and preserves unknown JSON keys in Extra.

#### `type ClubUserLessonsOptions` (struct)

```go
type ClubUserLessonsOptions struct {
	// Subdomain is the required Hotmart Club subdomain.
	Subdomain string
	// Select is an optional comma-separated field list for Custom Response.
	Select string
}
```

ClubUserLessonsOptions configures [ClubService.UserLessons].

**Campos:**

- `Subdomain` (`string`): Subdomain is the required Hotmart Club subdomain.
- `Select` (`string`): Select is an optional comma-separated field list for Custom Response.

#### `type ClubUserLessonsResponse` (struct)

```go
type ClubUserLessonsResponse struct {
	// Lessons lists lesson progress entries for the student.
	Lessons []ClubLessonProgress `json:"lessons"`
}
```

ClubUserLessonsResponse wraps the lessons progress list for a student.

**Campos:**

- `Lessons` (`[]ClubLessonProgress`) — tag ``json:"lessons"``: Lessons lists lesson progress entries for the student.

#### `type ClubUserProgress` (struct)

```go
type ClubUserProgress struct {
	// Completed is the number of completed lessons.
	Completed int `json:"completed"`
	// CompletedPercentage is the completion percentage (0..100).
	CompletedPercentage int `json:"completed_percentage"`
	// Total is the total number of lessons.
	Total int `json:"total"`
}
```

ClubUserProgress summarizes a student's course completion progress.

**Campos:**

- `Completed` (`int`) — tag ``json:"completed"``: Completed is the number of completed lessons.
- `CompletedPercentage` (`int`) — tag ``json:"completed_percentage"``: CompletedPercentage is the completion percentage (0..100).
- `Total` (`int`) — tag ``json:"total"``: Total is the total number of lessons.

#### `type ClubUsersOptions` (struct)

```go
type ClubUsersOptions struct {
	// ListOptions configures max_results, page_token, and select.
	ListOptions
	// Subdomain is the required Hotmart Club subdomain.
	Subdomain string
	// Email optionally filters students by email address.
	Email string
}
```

ClubUsersOptions configures [ClubService.Users] and [ClubService.AllUsers].

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions configures max_results, page_token, and select.
- `Subdomain` (`string`): Subdomain is the required Hotmart Club subdomain.
- `Email` (`string`): Email optionally filters students by email address.

#### `type CommissionEntry` (struct)

```go
type CommissionEntry struct {
	// Commission is the monetary amount of the commission.
	Commission Money `json:"commission"`
	// Source is the commission source role (for example, PRODUCER, AFFILIATE).
	Source string `json:"source"`
	// User identifies the commission recipient.
	User SaleProducer `json:"user"`
}
```

CommissionEntry describes an individual commission split for a sale.

**Campos:**

- `Commission` (`Money`) — tag ``json:"commission"``: Commission is the monetary amount of the commission.
- `Source` (`string`) — tag ``json:"source"``: Source is the commission source role (for example, PRODUCER, AFFILIATE).
- `User` (`SaleProducer`) — tag ``json:"user"``: User identifies the commission recipient.

#### `type CommissionRole` (named)

```go
type CommissionRole string
```

CommissionRole represents a participant's commission role in a sale.
Unknown values are preserved.

#### `type Coupon` (struct)

```go
type Coupon struct {
	// ID is the numeric coupon ID.
	ID int64 `json:"id"`
	// CouponCode is the coupon code string.
	CouponCode string `json:"coupon_code"`
	// Active reports whether the coupon is active.
	Active bool `json:"active"`
	// Status is the coupon status (for example, VALID, EXPIRED).
	Status string `json:"status"`
	// Discount is the exact decimal discount rate.
	Discount Decimal `json:"discount"`
	// StartDate is when the coupon becomes valid (Unix ms).
	StartDate EpochMillis `json:"start_date"`
	// EndDate is when the coupon expires (Unix ms).
	EndDate EpochMillis `json:"end_date"`
	// TimeZone preserves the raw timezone object returned by Hotmart. Kept as
	// raw JSON because the official documentation does not specify a fixed
	// schema for its sub-properties:
	// https://developers.hotmart.com/docs/pt-BR/v1/coupon/coupon-get-coupon/
	TimeZone json.RawMessage `json:"time_zone,omitempty"`
	// Affiliate is the optional restricted affiliate identifier.
	Affiliate string `json:"affiliate"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Coupon represents a Hotmart discount coupon.

**Campos:**

- `ID` (`int64`) — tag ``json:"id"``: ID is the numeric coupon ID.
- `CouponCode` (`string`) — tag ``json:"coupon_code"``: CouponCode is the coupon code string.
- `Active` (`bool`) — tag ``json:"active"``: Active reports whether the coupon is active.
- `Status` (`string`) — tag ``json:"status"``: Status is the coupon status (for example, VALID, EXPIRED).
- `Discount` (`Decimal`) — tag ``json:"discount"``: Discount is the exact decimal discount rate.
- `StartDate` (`EpochMillis`) — tag ``json:"start_date"``: StartDate is when the coupon becomes valid (Unix ms).
- `EndDate` (`EpochMillis`) — tag ``json:"end_date"``: EndDate is when the coupon expires (Unix ms).
- `TimeZone` (`json.RawMessage`) — tag ``json:"time_zone,omitempty"``: TimeZone preserves the raw timezone object returned by Hotmart. Kept as
- `Affiliate` (`string`) — tag ``json:"affiliate"``: Affiliate is the optional restricted affiliate identifier.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (c Coupon) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [Coupon] fields merged with unknown fields preserved in Extra.

```go
func (c *Coupon) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [Coupon] fields and preserves unknown JSON keys in Extra.

#### `type CouponsListOptions` (struct)

```go
type CouponsListOptions struct {
	// ListOptions configures max_results, page_token, and select.
	ListOptions
	// Code filters by coupon code.
	Code string
}
```

CouponsListOptions configures filters for [CouponsService.List] and
[CouponsService.All].

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions configures max_results, page_token, and select.
- `Code` (`string`): Code filters by coupon code.

#### `type CouponsService` (struct)

```go
type CouponsService struct {
	// client is the parent Hotmart API client.
	client *Client
}
```

CouponsService provides operations on Hotmart discount coupons. Note that
Hotmart does not support creating coupons for subscription products.

**Métodos:**

```go
func (s *CouponsService) All(ctx context.Context, productID int64, opts CouponsListOptions) iter.Seq2[Coupon, error]
```

- **Parâmetros:** `ctx context.Context`, `productID int64`, `opts CouponsListOptions`
- **Retornos:** `iter.Seq2[Coupon, error]`

All iterates over all pages of coupons for productID.

```go
func (s *CouponsService) Create(ctx context.Context, productID int64, req CreateCouponRequest) (Coupon, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `productID int64`, `req CreateCouponRequest`
- **Retornos:** `Coupon`, `*Response`, `error`

Create creates a discount coupon for productID via
POST /products/api/v1/product/{product_id}/coupon. Hotmart rejects
subscription products on this endpoint.

This write operation never retries automatically and never follows redirects.

```go
func (s *CouponsService) Delete(ctx context.Context, couponID int64) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `couponID int64`
- **Retornos:** `*Response`, `error`

Delete permanently removes a coupon via DELETE /products/api/v1/coupon/{coupon_id}.

WARNING: This operation deletes data. It never retries automatically after
failure and never follows HTTP redirects.

```go
func (s *CouponsService) List(ctx context.Context, productID int64, opts CouponsListOptions) (Page[Coupon], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `productID int64`, `opts CouponsListOptions`
- **Retornos:** `Page[Coupon]`, `*Response`, `error`

List retrieves a page of coupons for productID via
GET /products/api/v1/coupon/product/{product_id}.

#### `type CreateCouponRequest` (struct)

```go
type CreateCouponRequest struct {
	// Code is the coupon code string.
	Code string `json:"code"`
	// Discount is the exact decimal discount rate (for example, 0.20 for 20%).
	Discount Decimal `json:"discount"`
	// StartDate is the optional validity start timestamp (Unix ms).
	StartDate *EpochMillis `json:"start_date,omitempty"`
	// EndDate is the optional validity end timestamp (Unix ms).
	EndDate *EpochMillis `json:"end_date,omitempty"`
	// Affiliate is an optional affiliate identifier restricting the coupon.
	Affiliate string `json:"affiliate,omitempty"`
	// OfferIDs optionally restricts the coupon to specific offer IDs.
	OfferIDs []string `json:"offer_ids,omitempty"`
}
```

CreateCouponRequest configures [CouponsService.Create].

**Campos:**

- `Code` (`string`) — tag ``json:"code"``: Code is the coupon code string.
- `Discount` (`Decimal`) — tag ``json:"discount"``: Discount is the exact decimal discount rate (for example, 0.20 for 20%).
- `StartDate` (`*EpochMillis`) — tag ``json:"start_date,omitempty"``: StartDate is the optional validity start timestamp (Unix ms).
- `EndDate` (`*EpochMillis`) — tag ``json:"end_date,omitempty"``: EndDate is the optional validity end timestamp (Unix ms).
- `Affiliate` (`string`) — tag ``json:"affiliate,omitempty"``: Affiliate is an optional affiliate identifier restricting the coupon.
- `OfferIDs` (`[]string`) — tag ``json:"offer_ids,omitempty"``: OfferIDs optionally restricts the coupon to specific offer IDs.

#### `type CreatePaymentLinkOfferRequest` (struct)

```go
type CreatePaymentLinkOfferRequest struct {
	// Name is the offer display name.
	Name string `json:"name"`
	// Description is an optional offer description.
	Description string `json:"description,omitempty"`
	// Price is the offer price.
	Price Money `json:"price"`
	// PaymentTypes lists allowed payment types.
	PaymentTypes []PaymentType `json:"payment_types,omitempty"`
}
```

CreatePaymentLinkOfferRequest configures [PaymentLinksService.CreateOffer].

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the offer display name.
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description is an optional offer description.
- `Price` (`Money`) — tag ``json:"price"``: Price is the offer price.
- `PaymentTypes` (`[]PaymentType`) — tag ``json:"payment_types,omitempty"``: PaymentTypes lists allowed payment types.

#### `type CreatePaymentLinkPlanRequest` (struct)

```go
type CreatePaymentLinkPlanRequest struct {
	// Name is the subscription plan name.
	Name string `json:"name"`
	// Description is an optional plan description.
	Description string `json:"description,omitempty"`
	// Periodicity is the billing periodicity (for example, MONTHLY, YEARLY).
	Periodicity string `json:"periodicity"`
	// Price is the recurring price.
	Price Money `json:"price"`
	// MaxChargeCycles is the optional maximum number of charge cycles.
	MaxChargeCycles *int `json:"max_charge_cycles,omitempty"`
	// TrialPeriod is the optional trial duration in days.
	TrialPeriod *int `json:"trial_period,omitempty"`
}
```

CreatePaymentLinkPlanRequest configures [PaymentLinksService.CreatePlan].

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the subscription plan name.
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description is an optional plan description.
- `Periodicity` (`string`) — tag ``json:"periodicity"``: Periodicity is the billing periodicity (for example, MONTHLY, YEARLY).
- `Price` (`Money`) — tag ``json:"price"``: Price is the recurring price.
- `MaxChargeCycles` (`*int`) — tag ``json:"max_charge_cycles,omitempty"``: MaxChargeCycles is the optional maximum number of charge cycles.
- `TrialPeriod` (`*int`) — tag ``json:"trial_period,omitempty"``: TrialPeriod is the optional trial duration in days.

#### `type CreatePaymentLinkRequest` (struct)

```go
type CreatePaymentLinkRequest struct {
	// Name is the payment link display name.
	Name string `json:"name"`
	// Description is an optional description.
	Description string `json:"description,omitempty"`
	// Price is the payment link monetary price.
	Price Money `json:"price"`
	// PaymentTypes lists allowed payment types (for example, CREDIT_CARD, PIX).
	PaymentTypes []PaymentType `json:"payment_types,omitempty"`
	// MaxInstallments is the maximum number of credit card installments.
	MaxInstallments *int `json:"max_installments,omitempty"`
}
```

CreatePaymentLinkRequest configures [PaymentLinksService.Create].

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the payment link display name.
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description is an optional description.
- `Price` (`Money`) — tag ``json:"price"``: Price is the payment link monetary price.
- `PaymentTypes` (`[]PaymentType`) — tag ``json:"payment_types,omitempty"``: PaymentTypes lists allowed payment types (for example, CREDIT_CARD, PIX).
- `MaxInstallments` (`*int`) — tag ``json:"max_installments,omitempty"``: MaxInstallments is the maximum number of credit card installments.

#### `type Decimal` (named)

```go
type Decimal string
```

Decimal represents an exact decimal number serialized without float64
rounding errors. It accepts JSON numbers, numeric strings, and null when
unmarshaling, and emits a JSON number when marshaling.

**Construtores:**

```go
func DecimalFromCents(cents int64) Decimal
```

- **Parâmetros:** `cents int64`
- **Retornos:** `Decimal`

DecimalFromCents converts an integer minor-unit amount (such as BRL or USD
cents) into a [Decimal] with two fractional digits.

```go
func NewDecimal(s string) (Decimal, error)
```

- **Parâmetros:** `s string`
- **Retornos:** `Decimal`, `error`

NewDecimal validates and returns s as a [Decimal].

**Métodos:**

```go
func (d Decimal) IsZero() bool
```

- **Retornos:** `bool`

IsZero reports whether d is empty.

```go
func (d Decimal) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes d as a JSON number, or null when empty.

```go
func (d Decimal) String() string
```

- **Retornos:** `string`

String returns the decimal representation as a string.

```go
func (d *Decimal) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a JSON number, numeric string, or null into d.

#### `type Environment` (named)

```go
type Environment string
```

Environment identifies a target Hotmart API deployment environment.
Production and Sandbox require separate credentials created in the Hotmart
Developers panel; a credential cannot switch environments after creation.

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

#### `type EpochMillis` (struct)

```go
type EpochMillis struct {
	// time stores the underlying UTC instant.
	time time.Time
}
```

EpochMillis represents a UTC timestamp serialized as Unix epoch milliseconds
(int64), the standard date format across the Hotmart API.

**Construtores:**

```go
func EpochMillisFromUnixMilli(ms int64) EpochMillis
```

- **Parâmetros:** `ms int64`
- **Retornos:** `EpochMillis`

EpochMillisFromUnixMilli constructs an [EpochMillis] from a Unix timestamp
in milliseconds.

```go
func NewEpochMillis(t time.Time) EpochMillis
```

- **Parâmetros:** `t time.Time`
- **Retornos:** `EpochMillis`

NewEpochMillis wraps t (normalized to UTC and millisecond precision) as an
[EpochMillis]. A zero [time.Time] produces a zero [EpochMillis].

**Métodos:**

```go
func (e EpochMillis) IsZero() bool
```

- **Retornos:** `bool`

IsZero reports whether e represents the zero instant.

```go
func (e EpochMillis) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes e as an integer Unix millisecond timestamp, or null when
zero.

```go
func (e EpochMillis) String() string
```

- **Retornos:** `string`

String formats e in RFC 3339 format, or returns "" when zero.

```go
func (e EpochMillis) Time() time.Time
```

- **Retornos:** `time.Time`

Time returns the underlying UTC [time.Time], or the zero value if e is zero.

```go
func (e EpochMillis) UnixMilli() int64
```

- **Retornos:** `int64`

UnixMilli returns the timestamp as Unix milliseconds, or 0 if e is zero.

```go
func (e *EpochMillis) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a Unix millisecond integer, numeric string, RFC 3339
string, or null into e.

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

#### `type EventInfo` (struct)

```go
type EventInfo struct {
	// ID is the numeric event ID.
	ID int64 `json:"id"`
	// Name is the event name.
	Name string `json:"name"`
	// StartDate is when the event starts (Unix ms).
	StartDate EpochMillis `json:"start_date"`
	// EndDate is when the event ends (Unix ms).
	EndDate EpochMillis `json:"end_date"`
	// Location is the event venue or address.
	Location string `json:"location"`
	// Lots lists the ticket lots for the event.
	Lots []EventLot `json:"lots"`
	// TicketTypes lists the ticket types for the event.
	TicketTypes []EventTicketType `json:"ticket_types"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

EventInfo holds metadata for a Hotmart event.

**Campos:**

- `ID` (`int64`) — tag ``json:"id"``: ID is the numeric event ID.
- `Name` (`string`) — tag ``json:"name"``: Name is the event name.
- `StartDate` (`EpochMillis`) — tag ``json:"start_date"``: StartDate is when the event starts (Unix ms).
- `EndDate` (`EpochMillis`) — tag ``json:"end_date"``: EndDate is when the event ends (Unix ms).
- `Location` (`string`) — tag ``json:"location"``: Location is the event venue or address.
- `Lots` (`[]EventLot`) — tag ``json:"lots"``: Lots lists the ticket lots for the event.
- `TicketTypes` (`[]EventTicketType`) — tag ``json:"ticket_types"``: TicketTypes lists the ticket types for the event.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (e EventInfo) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [EventInfo] fields merged with unknown fields preserved in Extra.

```go
func (e *EventInfo) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [EventInfo] fields and preserves unknown JSON keys in Extra.

#### `type EventLot` (struct)

```go
type EventLot struct {
	// ID is the lot identifier.
	ID string `json:"id"`
	// Name is the lot name.
	Name string `json:"name"`
}
```

EventLot represents a ticket lot configured for an event.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the lot identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the lot name.

#### `type EventParticipant` (struct)

```go
type EventParticipant struct {
	// ETicket is the e-ticket code.
	ETicket string `json:"eticket"`
	// Status is the ticket status.
	Status string `json:"status"`
	// CheckinDate is when the participant checked in (Unix ms).
	CheckinDate EpochMillis `json:"checkin_date"`
	// ParticipantName is the attendee's name.
	ParticipantName string `json:"participant_name"`
	// ParticipantEmail is the attendee's email address.
	ParticipantEmail string `json:"participant_email"`
	// BuyerName is the ticket buyer's name.
	BuyerName string `json:"buyer_name"`
	// BuyerEmail is the ticket buyer's email address.
	BuyerEmail string `json:"buyer_email"`
	// TicketType is the ticket category name.
	TicketType string `json:"ticket_type"`
	// Lot is the ticket lot name.
	Lot string `json:"lot"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

EventParticipant represents a ticket holder for a Hotmart event.

**Campos:**

- `ETicket` (`string`) — tag ``json:"eticket"``: ETicket is the e-ticket code.
- `Status` (`string`) — tag ``json:"status"``: Status is the ticket status.
- `CheckinDate` (`EpochMillis`) — tag ``json:"checkin_date"``: CheckinDate is when the participant checked in (Unix ms).
- `ParticipantName` (`string`) — tag ``json:"participant_name"``: ParticipantName is the attendee's name.
- `ParticipantEmail` (`string`) — tag ``json:"participant_email"``: ParticipantEmail is the attendee's email address.
- `BuyerName` (`string`) — tag ``json:"buyer_name"``: BuyerName is the ticket buyer's name.
- `BuyerEmail` (`string`) — tag ``json:"buyer_email"``: BuyerEmail is the ticket buyer's email address.
- `TicketType` (`string`) — tag ``json:"ticket_type"``: TicketType is the ticket category name.
- `Lot` (`string`) — tag ``json:"lot"``: Lot is the ticket lot name.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (e EventParticipant) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [EventParticipant] fields merged with unknown fields preserved in Extra.

```go
func (e *EventParticipant) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [EventParticipant] fields and preserves unknown JSON keys in Extra.

#### `type EventParticipantsOptions` (struct)

```go
type EventParticipantsOptions struct {
	// ListOptions configures max_results, page_token, and select.
	ListOptions
	// BuyerEmail filters by buyer email.
	BuyerEmail string
	// ParticipantEmail filters by participant email.
	ParticipantEmail string
	// TicketStatus filters by ticket status.
	TicketStatus string
	// TicketType filters by ticket type.
	TicketType string
	// LotID filters by lot ID.
	LotID string
	// ETicket filters by e-ticket code.
	ETicket string
}
```

EventParticipantsOptions configures filters for
[TicketsService.Participants] and [TicketsService.AllParticipants].

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions configures max_results, page_token, and select.
- `BuyerEmail` (`string`): BuyerEmail filters by buyer email.
- `ParticipantEmail` (`string`): ParticipantEmail filters by participant email.
- `TicketStatus` (`string`): TicketStatus filters by ticket status.
- `TicketType` (`string`): TicketType filters by ticket type.
- `LotID` (`string`): LotID filters by lot ID.
- `ETicket` (`string`): ETicket filters by e-ticket code.

#### `type EventTicketType` (struct)

```go
type EventTicketType struct {
	// ID is the ticket type identifier.
	ID string `json:"id"`
	// Name is the ticket type name.
	Name string `json:"name"`
}
```

EventTicketType represents a ticket category configured for an event.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the ticket type identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the ticket type name.

#### `type GenerateBilletRequest` (struct)

```go
type GenerateBilletRequest struct {
	// DueDate is the optional new due date for the billet (Unix ms).
	DueDate *EpochMillis `json:"due_date,omitempty"`
}
```

GenerateBilletRequest holds optional parameters for
[SalesService.GenerateBillet].

**Campos:**

- `DueDate` (`*EpochMillis`) — tag ``json:"due_date,omitempty"``: DueDate is the optional new due date for the billet (Unix ms).

#### `type GenerateBilletResponse` (struct)

```go
type GenerateBilletResponse struct {
	// Transaction is the Hotmart transaction code.
	Transaction string `json:"transaction"`
	// BilletURL is the URL where the buyer can view or print the billet.
	BilletURL string `json:"billet_url"`
	// BilletBarcode is the numeric barcode line for payment.
	BilletBarcode string `json:"billet_barcode"`
	// DueDate is the billet due date (Unix ms).
	DueDate EpochMillis `json:"due_date"`
}
```

GenerateBilletResponse represents the newly generated bank slip (boleto).

**Campos:**

- `Transaction` (`string`) — tag ``json:"transaction"``: Transaction is the Hotmart transaction code.
- `BilletURL` (`string`) — tag ``json:"billet_url"``: BilletURL is the URL where the buyer can view or print the billet.
- `BilletBarcode` (`string`) — tag ``json:"billet_barcode"``: BilletBarcode is the numeric barcode line for payment.
- `DueDate` (`EpochMillis`) — tag ``json:"due_date"``: DueDate is the billet due date (Unix ms).

#### `type ListOptions` (struct)

```go
type ListOptions struct {
	// MaxResults is the maximum number of items requested per page
	// ("max_results"). Zero uses the server default.
	MaxResults int
	// PageToken is the opaque cursor from a previous [PageInfo.NextPageToken]
	// ("page_token").
	PageToken string
	// Select is an optional comma-separated list of fields for Hotmart Custom
	// Response filtering ("select").
	Select string
}
```

ListOptions configures cursor pagination and custom response field selection
for Hotmart list endpoints.

**Campos:**

- `MaxResults` (`int`): MaxResults is the maximum number of items requested per page
- `PageToken` (`string`): PageToken is the opaque cursor from a previous [PageInfo.NextPageToken]
- `Select` (`string`): Select is an optional comma-separated list of fields for Hotmart Custom

#### `type Money` (struct)

```go
type Money struct {
	// Value is the exact decimal amount.
	Value Decimal `json:"value"`
	// CurrencyCode is the ISO 4217 currency code (for example, "BRL" or "USD").
	CurrencyCode string `json:"currency_code,omitempty"`
}
```

Money represents a monetary amount with exact decimal precision (never
float64) and an ISO 4217 currency code as used by the Hotmart REST API.

**Campos:**

- `Value` (`Decimal`) — tag ``json:"value"``: Value is the exact decimal amount.
- `CurrencyCode` (`string`) — tag ``json:"currency_code,omitempty"``: CurrencyCode is the ISO 4217 currency code (for example, "BRL" or "USD").

#### `type NegotiateDiscount` (struct)

```go
type NegotiateDiscount struct {
	// Type is the discount type (for example, PERCENTAGE or FIXED).
	Type string `json:"type"`
	// Value is the exact decimal discount value.
	Value Decimal `json:"value"`
}
```

NegotiateDiscount specifies an optional discount applied during installment
negotiation.

**Campos:**

- `Type` (`string`) — tag ``json:"type"``: Type is the discount type (for example, PERCENTAGE or FIXED).
- `Value` (`Decimal`) — tag ``json:"value"``: Value is the exact decimal discount value.

#### `type NegotiateRequest` (struct)

```go
type NegotiateRequest struct {
	// SubscriptionID is the numeric ID of the overdue subscription.
	SubscriptionID int64 `json:"subscription_id"`
	// Recurrencies lists the overdue recurrence numbers to negotiate.
	Recurrencies []int `json:"recurrencies"`
	// PaymentType is the payment method to generate (for example, BILLET or PIX).
	PaymentType PaymentType `json:"payment_type"`
	// Discount is an optional discount applied to the negotiated total.
	Discount *NegotiateDiscount `json:"discount,omitempty"`
}
```

NegotiateRequest configures [NegotiateService.Generate].

**Campos:**

- `SubscriptionID` (`int64`) — tag ``json:"subscription_id"``: SubscriptionID is the numeric ID of the overdue subscription.
- `Recurrencies` (`[]int`) — tag ``json:"recurrencies"``: Recurrencies lists the overdue recurrence numbers to negotiate.
- `PaymentType` (`PaymentType`) — tag ``json:"payment_type"``: PaymentType is the payment method to generate (for example, BILLET or PIX).
- `Discount` (`*NegotiateDiscount`) — tag ``json:"discount,omitempty"``: Discount is an optional discount applied to the negotiated total.

**Métodos:**

```go
func (r NegotiateRequest) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [NegotiateRequest] ensuring required array fields marshal
as [] instead of null without mutating the caller's value.

#### `type NegotiateResponse` (struct)

```go
type NegotiateResponse struct {
	// Transaction is the Hotmart transaction code.
	Transaction string `json:"transaction"`
	// PaymentType is the generated payment type (BILLET or PIX).
	PaymentType PaymentType `json:"payment_type"`
	// BilletURL is the bank slip URL when payment_type is BILLET.
	BilletURL string `json:"billet_url"`
	// BilletBarcode is the bank slip barcode when payment_type is BILLET.
	BilletBarcode string `json:"billet_barcode"`
	// PixQRCode is the Pix QR code image/data when payment_type is PIX.
	PixQRCode string `json:"pix_qrcode"`
	// PixCode is the Pix copy-and-paste payload when payment_type is PIX.
	PixCode string `json:"pix_code"`
	// ExpirationDate is the payment expiration timestamp (Unix ms).
	ExpirationDate EpochMillis `json:"expiration_date"`
	// Amount is the negotiated total monetary amount.
	Amount Money `json:"amount"`
}
```

NegotiateResponse contains the generated billet or Pix payment data for a
negotiated installment.

**Campos:**

- `Transaction` (`string`) — tag ``json:"transaction"``: Transaction is the Hotmart transaction code.
- `PaymentType` (`PaymentType`) — tag ``json:"payment_type"``: PaymentType is the generated payment type (BILLET or PIX).
- `BilletURL` (`string`) — tag ``json:"billet_url"``: BilletURL is the bank slip URL when payment_type is BILLET.
- `BilletBarcode` (`string`) — tag ``json:"billet_barcode"``: BilletBarcode is the bank slip barcode when payment_type is BILLET.
- `PixQRCode` (`string`) — tag ``json:"pix_qrcode"``: PixQRCode is the Pix QR code image/data when payment_type is PIX.
- `PixCode` (`string`) — tag ``json:"pix_code"``: PixCode is the Pix copy-and-paste payload when payment_type is PIX.
- `ExpirationDate` (`EpochMillis`) — tag ``json:"expiration_date"``: ExpirationDate is the payment expiration timestamp (Unix ms).
- `Amount` (`Money`) — tag ``json:"amount"``: Amount is the negotiated total monetary amount.

#### `type NegotiateService` (struct)

```go
type NegotiateService struct {
	// client is the parent Hotmart API client.
	client *Client
}
```

NegotiateService provides installment negotiation operations for overdue
subscription recurrences.

**Métodos:**

```go
func (s *NegotiateService) Generate(ctx context.Context, req NegotiateRequest) (NegotiateResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `req NegotiateRequest`
- **Retornos:** `NegotiateResponse`, `*Response`, `error`

Generate creates a billet or Pix payment for overdue subscription
recurrences via POST /payments/api/v1/installments/negotiate.

WARNING: This operation creates a financial charge/payment instrument. It
never retries automatically after failure and never follows HTTP redirects.

#### `type Option` (named)

```go
type Option func(*config) error
```

Option configures a [Client] created by [NewClient] or [NewClientFromEnv].

**Construtores:**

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

WithEnvironment selects the target Hotmart API [Environment] ([Production] or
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
invalid header names or values as well as Authorization, Host, and
Content-Length.

```go
func WithLogger(logger *slog.Logger) Option
```

- **Parâmetros:** `logger *slog.Logger`
- **Retornos:** `Option`

WithLogger configures an [*slog.Logger] that receives Debug-level request
summaries without headers, bodies, or query strings.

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

WithRetry configures the [RetryPolicy] used for transient failures on
read-only requests.

```go
func WithSandbox() Option
```

- **Retornos:** `Option`

WithSandbox is a shorthand for [WithEnvironment]([Sandbox]).

```go
func WithSelect(fields ...string) Option
```

- **Parâmetros:** `fields ...string`
- **Retornos:** `Option`

WithSelect sets a default Hotmart Custom Response "select" query parameter
applied to requests that do not specify one explicitly.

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

WithUserAgent overrides the default User-Agent header ("hotmart-go/<Version>").

#### `type Page` (struct)

```go
type Page[T any] struct {
	// Items contains the resources returned in this page.
	Items []T `json:"items"`
	// PageInfo holds pagination metadata including NextPageToken.
	PageInfo PageInfo `json:"page_info"`
}
```

Page holds a single page of items returned by a cursor-paginated Hotmart
list endpoint.

**Campos:**

- `Items` (`[]T`) — tag ``json:"items"``: Items contains the resources returned in this page.
- `PageInfo` (`PageInfo`) — tag ``json:"page_info"``: PageInfo holds pagination metadata including NextPageToken.

#### `type PageInfo` (struct)

```go
type PageInfo struct {
	// TotalResults is the total number of matching items, when reported by the
	// endpoint.
	TotalResults int `json:"total_results,omitempty"`
	// NextPageToken is the opaque cursor for fetching the next page, or empty on
	// the last page.
	NextPageToken string `json:"next_page_token,omitempty"`
	// PrevPageToken is the opaque cursor for fetching the previous page, if any.
	PrevPageToken string `json:"prev_page_token,omitempty"`
	// ResultsPerPage is the number of results returned per page.
	ResultsPerPage int `json:"results_per_page,omitempty"`
}
```

PageInfo holds cursor pagination metadata returned by Hotmart list endpoints.

**Campos:**

- `TotalResults` (`int`) — tag ``json:"total_results,omitempty"``: TotalResults is the total number of matching items, when reported by the
- `NextPageToken` (`string`) — tag ``json:"next_page_token,omitempty"``: NextPageToken is the opaque cursor for fetching the next page, or empty on
- `PrevPageToken` (`string`) — tag ``json:"prev_page_token,omitempty"``: PrevPageToken is the opaque cursor for fetching the previous page, if any.
- `ResultsPerPage` (`int`) — tag ``json:"results_per_page,omitempty"``: ResultsPerPage is the number of results returned per page.

#### `type PartnerCredentialRequest` (struct)

```go
type PartnerCredentialRequest struct {
	// ClientID is the partner OAuth client ID.
	ClientID string `json:"client_id"`
	// ClientSecret is the partner OAuth client secret wrapped in [Secret].
	ClientSecret Secret `json:"-"`
	// TokenURL is the optional partner OAuth token URL.
	TokenURL string `json:"token_url,omitempty"`
}
```

PartnerCredentialRequest configures partner credential creation and updates.
ClientSecret is kept in [Secret] and serialized explicitly only in the
outgoing JSON request body.

**Campos:**

- `ClientID` (`string`) — tag ``json:"client_id"``: ClientID is the partner OAuth client ID.
- `ClientSecret` (`Secret`) — tag ``json:"-"``: ClientSecret is the partner OAuth client secret wrapped in [Secret].
- `TokenURL` (`string`) — tag ``json:"token_url,omitempty"``: TokenURL is the optional partner OAuth token URL.

#### `type PartnerCredentialResponse` (struct)

```go
type PartnerCredentialResponse struct {
	// ClientID is the partner client ID.
	ClientID string `json:"client_id"`
	// Status is the credential status.
	Status string `json:"status"`
}
```

PartnerCredentialResponse represents a registered partner credential.

**Campos:**

- `ClientID` (`string`) — tag ``json:"client_id"``: ClientID is the partner client ID.
- `Status` (`string`) — tag ``json:"status"``: Status is the credential status.

#### `type PaymentLink` (struct)

```go
type PaymentLink struct {
	// UCode is the unique payment link identifier.
	UCode string `json:"ucode"`
	// Name is the payment link name.
	Name string `json:"name"`
	// Description is the payment link description.
	Description string `json:"description"`
	// Status is the payment link status.
	Status string `json:"status"`
	// URL is the public checkout URL.
	URL string `json:"url"`
	// ProductID is the associated product ID.
	ProductID int64 `json:"product_id"`
	// Price is the payment link price.
	Price Money `json:"price"`
	// CreationDate is when the payment link was created (Unix ms).
	CreationDate EpochMillis `json:"creation_date"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

PaymentLink represents a Hotmart payment link.

**Campos:**

- `UCode` (`string`) — tag ``json:"ucode"``: UCode is the unique payment link identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the payment link name.
- `Description` (`string`) — tag ``json:"description"``: Description is the payment link description.
- `Status` (`string`) — tag ``json:"status"``: Status is the payment link status.
- `URL` (`string`) — tag ``json:"url"``: URL is the public checkout URL.
- `ProductID` (`int64`) — tag ``json:"product_id"``: ProductID is the associated product ID.
- `Price` (`Money`) — tag ``json:"price"``: Price is the payment link price.
- `CreationDate` (`EpochMillis`) — tag ``json:"creation_date"``: CreationDate is when the payment link was created (Unix ms).
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (p PaymentLink) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [PaymentLink] fields merged with unknown fields preserved in Extra.

```go
func (p *PaymentLink) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [PaymentLink] fields and preserves unknown JSON keys in Extra.

#### `type PaymentLinkOfferResponse` (struct)

```go
type PaymentLinkOfferResponse struct {
	// OfferCode is the generated offer code.
	OfferCode string `json:"offer_code"`
	// Name is the offer name.
	Name string `json:"name"`
	// URL is the checkout URL for the offer.
	URL string `json:"url"`
	// Price is the offer price.
	Price Money `json:"price"`
}
```

PaymentLinkOfferResponse represents the created additional offer.

**Campos:**

- `OfferCode` (`string`) — tag ``json:"offer_code"``: OfferCode is the generated offer code.
- `Name` (`string`) — tag ``json:"name"``: Name is the offer name.
- `URL` (`string`) — tag ``json:"url"``: URL is the checkout URL for the offer.
- `Price` (`Money`) — tag ``json:"price"``: Price is the offer price.

#### `type PaymentLinkPlanResponse` (struct)

```go
type PaymentLinkPlanResponse struct {
	// PlanCode is the generated plan code.
	PlanCode string `json:"plan_code"`
	// Name is the plan name.
	Name string `json:"name"`
	// URL is the checkout URL for the plan.
	URL string `json:"url"`
	// Periodicity is the billing periodicity.
	Periodicity string `json:"periodicity"`
	// Price is the plan price.
	Price Money `json:"price"`
}
```

PaymentLinkPlanResponse represents the created additional subscription plan.

**Campos:**

- `PlanCode` (`string`) — tag ``json:"plan_code"``: PlanCode is the generated plan code.
- `Name` (`string`) — tag ``json:"name"``: Name is the plan name.
- `URL` (`string`) — tag ``json:"url"``: URL is the checkout URL for the plan.
- `Periodicity` (`string`) — tag ``json:"periodicity"``: Periodicity is the billing periodicity.
- `Price` (`Money`) — tag ``json:"price"``: Price is the plan price.

#### `type PaymentLinksListOptions` (struct)

```go
type PaymentLinksListOptions struct {
	// ListOptions configures max_results, page_token, and select.
	ListOptions
	// ProductID filters by numeric product ID.
	ProductID int64
	// Status filters by payment link status.
	Status string
}
```

PaymentLinksListOptions configures filters for [PaymentLinksService.List]
and [PaymentLinksService.All].

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions configures max_results, page_token, and select.
- `ProductID` (`int64`): ProductID filters by numeric product ID.
- `Status` (`string`): Status filters by payment link status.

#### `type PaymentLinksService` (struct)

```go
type PaymentLinksService struct {
	// client is the parent Hotmart API client.
	client *Client
}
```

PaymentLinksService provides operations on Hotmart payment links, additional
offers/plans, and token-based charges.

**Métodos:**

```go
func (s *PaymentLinksService) All(ctx context.Context, opts PaymentLinksListOptions) iter.Seq2[PaymentLink, error]
```

- **Parâmetros:** `ctx context.Context`, `opts PaymentLinksListOptions`
- **Retornos:** `iter.Seq2[PaymentLink, error]`

All iterates over all pages of payment links.

```go
func (s *PaymentLinksService) ChargeByOffer(ctx context.Context, req ChargeByOfferRequest) (TokenChargeResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `req ChargeByOfferRequest`
- **Retornos:** `TokenChargeResponse`, `*Response`, `error`

ChargeByOffer charges a customer by offer code using a payment token via
POST /payments/api/v1/link/token/charge/offer.

WARNING: This operation moves money and charges the customer immediately. It
never retries automatically after failure and never follows HTTP redirects.

```go
func (s *PaymentLinksService) ChargeByValue(ctx context.Context, req ChargeByValueRequest) (TokenChargeResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `req ChargeByValueRequest`
- **Retornos:** `TokenChargeResponse`, `*Response`, `error`

ChargeByValue charges a customer by value using a payment token via
POST /payments/api/v1/link/token/charge/value.

WARNING: This operation moves money and charges the customer immediately. It
never retries automatically after failure and never follows HTTP redirects.

```go
func (s *PaymentLinksService) Create(ctx context.Context, req CreatePaymentLinkRequest) (PaymentLink, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `req CreatePaymentLinkRequest`
- **Retornos:** `PaymentLink`, `*Response`, `error`

Create creates a new payment link via POST /payments/api/v1/link.

WARNING: This operation creates a financial checkout link. It never retries
automatically after failure and never follows HTTP redirects.

```go
func (s *PaymentLinksService) CreateOffer(ctx context.Context, paymentLinkUCode string, req CreatePaymentLinkOfferRequest) (PaymentLinkOfferResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `paymentLinkUCode string`, `req CreatePaymentLinkOfferRequest`
- **Retornos:** `PaymentLinkOfferResponse`, `*Response`, `error`

CreateOffer creates an additional offer on paymentLinkUCode via
POST /payments/api/v1/link/{payment_link_ucode}/offer.

WARNING: This operation creates a billable offer. It never retries
automatically after failure and never follows HTTP redirects.

```go
func (s *PaymentLinksService) CreatePlan(ctx context.Context, paymentLinkUCode string, req CreatePaymentLinkPlanRequest) (PaymentLinkPlanResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `paymentLinkUCode string`, `req CreatePaymentLinkPlanRequest`
- **Retornos:** `PaymentLinkPlanResponse`, `*Response`, `error`

CreatePlan creates an additional subscription plan on paymentLinkUCode via
POST /payments/api/v1/link/{payment_link_ucode}/plan.

WARNING: This operation creates a recurring billing plan. It never retries
automatically after failure and never follows HTTP redirects.

```go
func (s *PaymentLinksService) List(ctx context.Context, opts PaymentLinksListOptions) (Page[PaymentLink], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts PaymentLinksListOptions`
- **Retornos:** `Page[PaymentLink]`, `*Response`, `error`

List retrieves a page of payment links via GET /payments/api/v1/link.

#### `type PaymentType` (named)

```go
type PaymentType string
```

PaymentType represents a Hotmart payment type. Unknown values are preserved.

#### `type PhysicalDimensions` (struct)

```go
type PhysicalDimensions struct {
	// HeightCM is the package height in centimeters.
	HeightCM Decimal `json:"height_cm,omitempty"`
	// WidthCM is the package width in centimeters.
	WidthCM Decimal `json:"width_cm,omitempty"`
	// LengthCM is the package length in centimeters.
	LengthCM Decimal `json:"length_cm,omitempty"`
}
```

PhysicalDimensions specifies the package dimensions of a physical product in
centimeters using exact decimals.

**Campos:**

- `HeightCM` (`Decimal`) — tag ``json:"height_cm,omitempty"``: HeightCM is the package height in centimeters.
- `WidthCM` (`Decimal`) — tag ``json:"width_cm,omitempty"``: WidthCM is the package width in centimeters.
- `LengthCM` (`Decimal`) — tag ``json:"length_cm,omitempty"``: LengthCM is the package length in centimeters.

#### `type PhysicalProductBatchItem` (struct)

```go
type PhysicalProductBatchItem struct {
	// ProductUCode is the created product UCode on success.
	ProductUCode string `json:"product_ucode"`
	// SKU is the item SKU.
	SKU string `json:"sku"`
	// Status is the item outcome status.
	Status string `json:"status"`
	// Error holds the failure reason when the item failed.
	Error string `json:"error"`
}
```

PhysicalProductBatchItem represents a single per-item outcome in
[PhysicalProductBatchResponse].

**Campos:**

- `ProductUCode` (`string`) — tag ``json:"product_ucode"``: ProductUCode is the created product UCode on success.
- `SKU` (`string`) — tag ``json:"sku"``: SKU is the item SKU.
- `Status` (`string`) — tag ``json:"status"``: Status is the item outcome status.
- `Error` (`string`) — tag ``json:"error"``: Error holds the failure reason when the item failed.

#### `type PhysicalProductBatchRequest` (struct)

```go
type PhysicalProductBatchRequest struct {
	// Products lists the physical products to create in batch.
	Products []PhysicalProductV2Request `json:"products"`
}
```

PhysicalProductBatchRequest configures [PhysicalProductsService.CreateBatch].

**Campos:**

- `Products` (`[]PhysicalProductV2Request`) — tag ``json:"products"``: Products lists the physical products to create in batch.

**Métodos:**

```go
func (r PhysicalProductBatchRequest) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [PhysicalProductBatchRequest] ensuring required array
fields marshal as [] instead of null without mutating the caller's value.

#### `type PhysicalProductBatchResponse` (struct)

```go
type PhysicalProductBatchResponse struct {
	// Succeeded lists items created successfully.
	Succeeded []PhysicalProductBatchItem `json:"succeeded"`
	// Failed lists items that failed with per-item errors.
	Failed []PhysicalProductBatchItem `json:"failed"`
}
```

PhysicalProductBatchResponse separates per-item successes and failures for
[PhysicalProductsService.CreateBatch].

**Campos:**

- `Succeeded` (`[]PhysicalProductBatchItem`) — tag ``json:"succeeded"``: Succeeded lists items created successfully.
- `Failed` (`[]PhysicalProductBatchItem`) — tag ``json:"failed"``: Failed lists items that failed with per-item errors.

#### `type PhysicalProductResponse` (struct)

```go
type PhysicalProductResponse struct {
	// ProductUCode is the unique physical product UCode.
	ProductUCode string `json:"product_ucode"`
	// ProductID is the numeric product ID.
	ProductID int64 `json:"product_id"`
	// Name is the product name.
	Name string `json:"name"`
	// Status is the product status.
	Status string `json:"status"`
}
```

PhysicalProductResponse represents a physical product resource returned by
create and update endpoints.

**Campos:**

- `ProductUCode` (`string`) — tag ``json:"product_ucode"``: ProductUCode is the unique physical product UCode.
- `ProductID` (`int64`) — tag ``json:"product_id"``: ProductID is the numeric product ID.
- `Name` (`string`) — tag ``json:"name"``: Name is the product name.
- `Status` (`string`) — tag ``json:"status"``: Status is the product status.

#### `type PhysicalProductStatusRequest` (struct)

```go
type PhysicalProductStatusRequest struct {
	// Status is the new sales status (for example, ACTIVE, PAUSED).
	Status string `json:"status"`
}
```

PhysicalProductStatusRequest configures
[PhysicalProductsService.UpdateStatus].

**Campos:**

- `Status` (`string`) — tag ``json:"status"``: Status is the new sales status (for example, ACTIVE, PAUSED).

#### `type PhysicalProductStatusResponse` (struct)

```go
type PhysicalProductStatusResponse struct {
	// ProductUCode is the physical product UCode.
	ProductUCode string `json:"product_ucode"`
	// Status is the updated sales status.
	Status string `json:"status"`
}
```

PhysicalProductStatusResponse represents the updated physical product status.

**Campos:**

- `ProductUCode` (`string`) — tag ``json:"product_ucode"``: ProductUCode is the physical product UCode.
- `Status` (`string`) — tag ``json:"status"``: Status is the updated sales status.

#### `type PhysicalProductUpdateRequest` (struct)

```go
type PhysicalProductUpdateRequest struct {
	// Name optionally updates the product name.
	Name *string `json:"name,omitempty"`
	// Description optionally updates the product description.
	Description *string `json:"description,omitempty"`
	// Category optionally updates the product category.
	Category *string `json:"category,omitempty"`
	// Price optionally updates the product price.
	Price *Money `json:"price,omitempty"`
}
```

PhysicalProductUpdateRequest configures [PhysicalProductsService.Update].

**Campos:**

- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name optionally updates the product name.
- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description optionally updates the product description.
- `Category` (`*string`) — tag ``json:"category,omitempty"``: Category optionally updates the product category.
- `Price` (`*Money`) — tag ``json:"price,omitempty"``: Price optionally updates the product price.

#### `type PhysicalProductV1Request` (struct)

```go
type PhysicalProductV1Request struct {
	// Name is the product name.
	Name string `json:"name"`
	// Description is an optional product description.
	Description string `json:"description,omitempty"`
	// Category is an optional product category.
	Category string `json:"category,omitempty"`
	// SKU is an optional stock keeping unit identifier.
	SKU string `json:"sku,omitempty"`
	// Price is the product monetary price.
	Price Money `json:"price"`
	// WeightGrams is the optional product weight in grams.
	WeightGrams *int `json:"weight_grams,omitempty"`
	// Dimensions holds optional package dimensions.
	Dimensions *PhysicalDimensions `json:"dimensions,omitempty"`
}
```

PhysicalProductV1Request configures [PhysicalProductsService.CreateV1].

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the product name.
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description is an optional product description.
- `Category` (`string`) — tag ``json:"category,omitempty"``: Category is an optional product category.
- `SKU` (`string`) — tag ``json:"sku,omitempty"``: SKU is an optional stock keeping unit identifier.
- `Price` (`Money`) — tag ``json:"price"``: Price is the product monetary price.
- `WeightGrams` (`*int`) — tag ``json:"weight_grams,omitempty"``: WeightGrams is the optional product weight in grams.
- `Dimensions` (`*PhysicalDimensions`) — tag ``json:"dimensions,omitempty"``: Dimensions holds optional package dimensions.

#### `type PhysicalProductV2Request` (struct)

```go
type PhysicalProductV2Request struct {
	// Name is the product name.
	Name string `json:"name"`
	// Description is an optional product description.
	Description string `json:"description,omitempty"`
	// Category is an optional product category.
	Category string `json:"category,omitempty"`
	// Variants lists the SKU variants of the physical product.
	Variants []PhysicalProductVariant `json:"variants"`
}
```

PhysicalProductV2Request configures [PhysicalProductsService.CreateV2].

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the product name.
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description is an optional product description.
- `Category` (`string`) — tag ``json:"category,omitempty"``: Category is an optional product category.
- `Variants` (`[]PhysicalProductVariant`) — tag ``json:"variants"``: Variants lists the SKU variants of the physical product.

**Métodos:**

```go
func (r PhysicalProductV2Request) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [PhysicalProductV2Request] ensuring required array fields
marshal as [] instead of null without mutating the caller's value.

#### `type PhysicalProductVariant` (struct)

```go
type PhysicalProductVariant struct {
	// SKU is the variant stock keeping unit.
	SKU string `json:"sku"`
	// Name is the variant display name.
	Name string `json:"name"`
	// Price is the variant monetary price.
	Price Money `json:"price"`
	// Stock is the available stock count.
	Stock *int `json:"stock,omitempty"`
	// Attributes preserves free-form variant attributes as raw JSON because
	// attribute keys and values are product-defined and open-ended:
	// https://developers.hotmart.com/docs/pt-BR/v2/physical-product/pp-product-create/
	Attributes json.RawMessage `json:"attributes,omitempty"`
}
```

PhysicalProductVariant describes a SKU variant of a physical product.

**Campos:**

- `SKU` (`string`) — tag ``json:"sku"``: SKU is the variant stock keeping unit.
- `Name` (`string`) — tag ``json:"name"``: Name is the variant display name.
- `Price` (`Money`) — tag ``json:"price"``: Price is the variant monetary price.
- `Stock` (`*int`) — tag ``json:"stock,omitempty"``: Stock is the available stock count.
- `Attributes` (`json.RawMessage`) — tag ``json:"attributes,omitempty"``: Attributes preserves free-form variant attributes as raw JSON because

#### `type PhysicalProductVariantsRequest` (struct)

```go
type PhysicalProductVariantsRequest struct {
	// Variants lists the variants to update.
	Variants []PhysicalProductVariant `json:"variants"`
}
```

PhysicalProductVariantsRequest configures
[PhysicalProductsService.UpdateVariants].

**Campos:**

- `Variants` (`[]PhysicalProductVariant`) — tag ``json:"variants"``: Variants lists the variants to update.

**Métodos:**

```go
func (r PhysicalProductVariantsRequest) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [PhysicalProductVariantsRequest] ensuring required array
fields marshal as [] instead of null without mutating the caller's value.

#### `type PhysicalProductsService` (struct)

```go
type PhysicalProductsService struct {
	// client is the parent Hotmart API client.
	client *Client
}
```

PhysicalProductsService provides partner-authorized operations on Hotmart
physical products, variants, partner credentials, physical webhooks, and
shipment logistics.

**Métodos:**

```go
func (s *PhysicalProductsService) CreateBatch(ctx context.Context, req PhysicalProductBatchRequest) (PhysicalProductBatchResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `req PhysicalProductBatchRequest`
- **Retornos:** `PhysicalProductBatchResponse`, `*Response`, `error`

CreateBatch creates physical products in batch via
POST /physicalproducts/api/v1/batch/product, returning per-item successes
and failures. Never retries automatically.

```go
func (s *PhysicalProductsService) CreateCredential(ctx context.Context, req PartnerCredentialRequest) (PartnerCredentialResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `req PartnerCredentialRequest`
- **Retornos:** `PartnerCredentialResponse`, `*Response`, `error`

CreateCredential registers a partner credential via
POST /physicalproducts/api/v1/credentials. Never retries automatically.

```go
func (s *PhysicalProductsService) CreateV1(ctx context.Context, req PhysicalProductV1Request) (PhysicalProductResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `req PhysicalProductV1Request`
- **Retornos:** `PhysicalProductResponse`, `*Response`, `error`

CreateV1 creates a physical product via POST /physicalproducts/api/v1/product.
Restricted to authorized Hotmart partners. Never retries automatically.

```go
func (s *PhysicalProductsService) CreateV2(ctx context.Context, req PhysicalProductV2Request) (PhysicalProductResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `req PhysicalProductV2Request`
- **Retornos:** `PhysicalProductResponse`, `*Response`, `error`

CreateV2 creates a physical product with variants via
POST /physicalproducts/api/v2/product. Restricted to authorized Hotmart
partners. Never retries automatically.

```go
func (s *PhysicalProductsService) CreateWebhook(ctx context.Context, req PhysicalWebhookRequest) (PhysicalWebhookResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `req PhysicalWebhookRequest`
- **Retornos:** `PhysicalWebhookResponse`, `*Response`, `error`

CreateWebhook registers a physical product webhook via
POST /physicalproducts/api/v1/webhook. Never retries automatically.

```go
func (s *PhysicalProductsService) DeleteCredential(ctx context.Context, clientID string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `clientID string`
- **Retornos:** `*Response`, `error`

DeleteCredential deletes a partner credential via
DELETE /physicalproducts/api/v1/credentials/{client_id}.

WARNING: This operation deletes credentials. It never retries automatically
and never follows HTTP redirects.

```go
func (s *PhysicalProductsService) DeleteWebhook(ctx context.Context, webhookID string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `webhookID string`
- **Retornos:** `*Response`, `error`

DeleteWebhook deletes a physical product webhook via
DELETE /physicalproducts/api/v1/webhook/{webhook_id}.

WARNING: This operation deletes a webhook configuration. It never retries
automatically and never follows HTTP redirects.

```go
func (s *PhysicalProductsService) SendShipmentTracking(ctx context.Context, req ShipmentTrackingRequest) (ShipmentTrackingResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `req ShipmentTrackingRequest`
- **Retornos:** `ShipmentTrackingResponse`, `*Response`, `error`

SendShipmentTracking sends shipment tracking events via
POST /physicalproducts/api/v1/shipments/tracking. Never retries
automatically.

```go
func (s *PhysicalProductsService) Update(ctx context.Context, productUCode string, req PhysicalProductUpdateRequest) (PhysicalProductResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `productUCode string`, `req PhysicalProductUpdateRequest`
- **Retornos:** `PhysicalProductResponse`, `*Response`, `error`

Update updates a physical product via
PUT /physicalproducts/api/v1/product/{product_ucode}. Never retries
automatically.

```go
func (s *PhysicalProductsService) UpdateCredential(ctx context.Context, clientID string, req PartnerCredentialRequest) (PartnerCredentialResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `clientID string`, `req PartnerCredentialRequest`
- **Retornos:** `PartnerCredentialResponse`, `*Response`, `error`

UpdateCredential updates a partner credential via
PUT /physicalproducts/api/v1/credentials/{client_id}. Never retries
automatically.

```go
func (s *PhysicalProductsService) UpdateShipmentStatus(ctx context.Context, req ShipmentStatusRequest) (ShipmentStatusResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `req ShipmentStatusRequest`
- **Retornos:** `ShipmentStatusResponse`, `*Response`, `error`

UpdateShipmentStatus sends a new shipment logistics status via
POST /physicalproducts/api/v1/shipments/status. Never retries automatically.

```go
func (s *PhysicalProductsService) UpdateStatus(ctx context.Context, productUCode string, req PhysicalProductStatusRequest) (PhysicalProductStatusResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `productUCode string`, `req PhysicalProductStatusRequest`
- **Retornos:** `PhysicalProductStatusResponse`, `*Response`, `error`

UpdateStatus updates the sales status of a physical product via
PUT /physicalproducts/api/v1/product/{product_ucode}/status. Never retries
automatically.

```go
func (s *PhysicalProductsService) UpdateVariants(ctx context.Context, productUCode string, req PhysicalProductVariantsRequest) (PhysicalProductResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `productUCode string`, `req PhysicalProductVariantsRequest`
- **Retornos:** `PhysicalProductResponse`, `*Response`, `error`

UpdateVariants updates variants of a physical product via
PATCH /physicalproducts/api/v1/product/{product_ucode}/variants. Never
retries automatically.

```go
func (s *PhysicalProductsService) UpdateWebhook(ctx context.Context, webhookID string, req PhysicalWebhookRequest) (PhysicalWebhookResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `webhookID string`, `req PhysicalWebhookRequest`
- **Retornos:** `PhysicalWebhookResponse`, `*Response`, `error`

UpdateWebhook updates a physical product webhook via
PUT /physicalproducts/api/v1/webhook/{webhook_id}. Never retries
automatically.

#### `type PhysicalWebhookRequest` (struct)

```go
type PhysicalWebhookRequest struct {
	// URL is the HTTPS destination URL for webhook deliveries.
	URL string `json:"url"`
	// Events lists the subscribed event names.
	Events []string `json:"events"`
	// Hottok is the optional verification token wrapped in [Secret].
	Hottok Secret `json:"-"`
}
```

PhysicalWebhookRequest configures physical product webhook creation and
updates. Hottok is kept in [Secret] and never exposed by [fmt] or JSON
marshaling of the struct itself.

**Campos:**

- `URL` (`string`) — tag ``json:"url"``: URL is the HTTPS destination URL for webhook deliveries.
- `Events` (`[]string`) — tag ``json:"events"``: Events lists the subscribed event names.
- `Hottok` (`Secret`) — tag ``json:"-"``: Hottok is the optional verification token wrapped in [Secret].

**Métodos:**

```go
func (r PhysicalWebhookRequest) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [PhysicalWebhookRequest] ensuring required array fields
marshal as [] instead of null without mutating the caller's value.

#### `type PhysicalWebhookResponse` (struct)

```go
type PhysicalWebhookResponse struct {
	// WebhookID is the unique webhook identifier.
	WebhookID string `json:"webhook_id"`
	// URL is the webhook destination URL.
	URL string `json:"url"`
	// Events lists the subscribed event names.
	Events []string `json:"events"`
	// Status is the webhook status.
	Status string `json:"status"`
}
```

PhysicalWebhookResponse represents a registered physical product webhook.

**Campos:**

- `WebhookID` (`string`) — tag ``json:"webhook_id"``: WebhookID is the unique webhook identifier.
- `URL` (`string`) — tag ``json:"url"``: URL is the webhook destination URL.
- `Events` (`[]string`) — tag ``json:"events"``: Events lists the subscribed event names.
- `Status` (`string`) — tag ``json:"status"``: Status is the webhook status.

#### `type PlatformFee` (struct)

```go
type PlatformFee struct {
	// Total is the total fee amount.
	Total Decimal `json:"total"`
	// Fixed is the fixed fee component.
	Fixed Decimal `json:"fixed"`
	// CurrencyCode is the ISO 4217 currency code.
	CurrencyCode string `json:"currency_code"`
	// Base is the base amount used to compute the fee.
	Base Decimal `json:"base"`
	// Percentage is the percentage fee rate.
	Percentage Decimal `json:"percentage"`
}
```

PlatformFee describes Hotmart platform fees applied to a sale.

**Campos:**

- `Total` (`Decimal`) — tag ``json:"total"``: Total is the total fee amount.
- `Fixed` (`Decimal`) — tag ``json:"fixed"``: Fixed is the fixed fee component.
- `CurrencyCode` (`string`) — tag ``json:"currency_code"``: CurrencyCode is the ISO 4217 currency code.
- `Base` (`Decimal`) — tag ``json:"base"``: Base is the base amount used to compute the fee.
- `Percentage` (`Decimal`) — tag ``json:"percentage"``: Percentage is the percentage fee rate.

#### `type Product` (struct)

```go
type Product struct {
	// ID is the numeric product ID.
	ID int64 `json:"id"`
	// Name is the product name.
	Name string `json:"name"`
	// UCode is the unique product UCode.
	UCode string `json:"ucode"`
	// Status is the product status.
	Status ProductStatus `json:"status"`
	// CreatedAt is when the product was created (Unix ms).
	CreatedAt EpochMillis `json:"created_at"`
	// Format is the product format (for example, EBOOK, ONLINE_COURSE).
	Format string `json:"format"`
	// IsSubscription reports whether the product is a subscription.
	IsSubscription bool `json:"is_subscription"`
	// WarrantyPeriod is the warranty period in days.
	WarrantyPeriod int `json:"warranty_period"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Product represents a Hotmart product.

**Campos:**

- `ID` (`int64`) — tag ``json:"id"``: ID is the numeric product ID.
- `Name` (`string`) — tag ``json:"name"``: Name is the product name.
- `UCode` (`string`) — tag ``json:"ucode"``: UCode is the unique product UCode.
- `Status` (`ProductStatus`) — tag ``json:"status"``: Status is the product status.
- `CreatedAt` (`EpochMillis`) — tag ``json:"created_at"``: CreatedAt is when the product was created (Unix ms).
- `Format` (`string`) — tag ``json:"format"``: Format is the product format (for example, EBOOK, ONLINE_COURSE).
- `IsSubscription` (`bool`) — tag ``json:"is_subscription"``: IsSubscription reports whether the product is a subscription.
- `WarrantyPeriod` (`int`) — tag ``json:"warranty_period"``: WarrantyPeriod is the warranty period in days.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (p Product) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [Product] fields merged with unknown fields preserved in Extra.

```go
func (p *Product) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [Product] fields and preserves unknown JSON keys in Extra.

#### `type ProductConfigurationRequest` (struct)

```go
type ProductConfigurationRequest struct {
	// BlockTransactionalEmails blocks (true) or enables (false) Hotmart
	// transactional emails for the product. Required: must be non-nil.
	BlockTransactionalEmails *bool `json:"block_transactional_emails"`
}
```

ProductConfigurationRequest configures [ProductsService.UpdateConfiguration].

**Campos:**

- `BlockTransactionalEmails` (`*bool`) — tag ``json:"block_transactional_emails"``: BlockTransactionalEmails blocks (true) or enables (false) Hotmart

#### `type ProductConfigurationResponse` (struct)

```go
type ProductConfigurationResponse struct {
	// ProductID is the numeric product ID.
	ProductID int64 `json:"product_id"`
	// BlockTransactionalEmails reports whether Hotmart transactional emails are
	// blocked for the product.
	BlockTransactionalEmails bool `json:"block_transactional_emails"`
}
```

ProductConfigurationResponse represents the updated product email
configuration.

**Campos:**

- `ProductID` (`int64`) — tag ``json:"product_id"``: ProductID is the numeric product ID.
- `BlockTransactionalEmails` (`bool`) — tag ``json:"block_transactional_emails"``: BlockTransactionalEmails reports whether Hotmart transactional emails are

#### `type ProductOffer` (struct)

```go
type ProductOffer struct {
	// Code is the offer code.
	Code string `json:"code"`
	// Name is the offer name.
	Name string `json:"name"`
	// Description is the offer description.
	Description string `json:"description"`
	// PaymentMode is the offer payment mode.
	PaymentMode string `json:"payment_mode"`
	// Price is the offer price.
	Price Money `json:"price"`
	// IsMainOffer reports whether this is the product's main offer.
	IsMainOffer bool `json:"is_main_offer"`
	// IsCurrencyConversionEnabled reports whether currency conversion is enabled.
	IsCurrencyConversionEnabled bool `json:"is_currency_conversion_enabled"`
	// IsSmartRecoveryEnabled reports whether Smart Recovery is enabled.
	IsSmartRecoveryEnabled bool `json:"is_smart_recovery_enabled"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ProductOffer represents an offer belonging to a product.

**Campos:**

- `Code` (`string`) — tag ``json:"code"``: Code is the offer code.
- `Name` (`string`) — tag ``json:"name"``: Name is the offer name.
- `Description` (`string`) — tag ``json:"description"``: Description is the offer description.
- `PaymentMode` (`string`) — tag ``json:"payment_mode"``: PaymentMode is the offer payment mode.
- `Price` (`Money`) — tag ``json:"price"``: Price is the offer price.
- `IsMainOffer` (`bool`) — tag ``json:"is_main_offer"``: IsMainOffer reports whether this is the product's main offer.
- `IsCurrencyConversionEnabled` (`bool`) — tag ``json:"is_currency_conversion_enabled"``: IsCurrencyConversionEnabled reports whether currency conversion is enabled.
- `IsSmartRecoveryEnabled` (`bool`) — tag ``json:"is_smart_recovery_enabled"``: IsSmartRecoveryEnabled reports whether Smart Recovery is enabled.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (p ProductOffer) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [ProductOffer] fields merged with unknown fields preserved in Extra.

```go
func (p *ProductOffer) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [ProductOffer] fields and preserves unknown JSON keys in Extra.

#### `type ProductPlan` (struct)

```go
type ProductPlan struct {
	// Code is the plan code.
	Code string `json:"code"`
	// Name is the plan name.
	Name string `json:"name"`
	// Description is the plan description.
	Description string `json:"description"`
	// PaymentMode is the payment mode.
	PaymentMode string `json:"payment_mode"`
	// Periodicity is the billing periodicity.
	Periodicity string `json:"periodicity"`
	// MaxChargeCycles is the maximum number of charge cycles.
	MaxChargeCycles int `json:"max_charge_cycles"`
	// TrialPeriod is the trial period in days.
	TrialPeriod int `json:"trial_period"`
	// Price is the plan price.
	Price Money `json:"price"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ProductPlan represents a subscription plan belonging to a product.

**Campos:**

- `Code` (`string`) — tag ``json:"code"``: Code is the plan code.
- `Name` (`string`) — tag ``json:"name"``: Name is the plan name.
- `Description` (`string`) — tag ``json:"description"``: Description is the plan description.
- `PaymentMode` (`string`) — tag ``json:"payment_mode"``: PaymentMode is the payment mode.
- `Periodicity` (`string`) — tag ``json:"periodicity"``: Periodicity is the billing periodicity.
- `MaxChargeCycles` (`int`) — tag ``json:"max_charge_cycles"``: MaxChargeCycles is the maximum number of charge cycles.
- `TrialPeriod` (`int`) — tag ``json:"trial_period"``: TrialPeriod is the trial period in days.
- `Price` (`Money`) — tag ``json:"price"``: Price is the plan price.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (p ProductPlan) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [ProductPlan] fields merged with unknown fields preserved in Extra.

```go
func (p *ProductPlan) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [ProductPlan] fields and preserves unknown JSON keys in Extra.

#### `type ProductStatus` (named)

```go
type ProductStatus string
```

ProductStatus represents a Hotmart product status. Unknown values are
preserved as-is.

#### `type ProductsListOptions` (struct)

```go
type ProductsListOptions struct {
	// ListOptions configures max_results, page_token, and select.
	ListOptions
	// ID filters by numeric product ID.
	ID int64
	// Status filters by product status.
	Status ProductStatus
	// Format filters by product format.
	Format string
}
```

ProductsListOptions configures filters for [ProductsService.List] and
[ProductsService.All].

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions configures max_results, page_token, and select.
- `ID` (`int64`): ID filters by numeric product ID.
- `Status` (`ProductStatus`): Status filters by product status.
- `Format` (`string`): Format filters by product format.

#### `type ProductsService` (struct)

```go
type ProductsService struct {
	// client is the parent Hotmart API client.
	client *Client
}
```

ProductsService provides operations on Hotmart products, offers, plans, and
transactional email configuration.

**Métodos:**

```go
func (s *ProductsService) All(ctx context.Context, opts ProductsListOptions) iter.Seq2[Product, error]
```

- **Parâmetros:** `ctx context.Context`, `opts ProductsListOptions`
- **Retornos:** `iter.Seq2[Product, error]`

All iterates over all pages of products.

```go
func (s *ProductsService) List(ctx context.Context, opts ProductsListOptions) (Page[Product], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ProductsListOptions`
- **Retornos:** `Page[Product]`, `*Response`, `error`

List retrieves a page of products via GET /products/api/v1/products.

```go
func (s *ProductsService) Offers(ctx context.Context, ucode string, opts ListOptions) (Page[ProductOffer], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ucode string`, `opts ListOptions`
- **Retornos:** `Page[ProductOffer]`, `*Response`, `error`

Offers retrieves a page of offers for product ucode via
GET /products/api/v1/products/{ucode}/offers.

```go
func (s *ProductsService) Plans(ctx context.Context, ucode string, opts ListOptions) (Page[ProductPlan], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ucode string`, `opts ListOptions`
- **Retornos:** `Page[ProductPlan]`, `*Response`, `error`

Plans retrieves a page of subscription plans for product ucode via
GET /products/api/v1/products/{ucode}/plans.

```go
func (s *ProductsService) UpdateConfiguration(ctx context.Context, productID int64, req ProductConfigurationRequest) (ProductConfigurationResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `productID int64`, `req ProductConfigurationRequest`
- **Retornos:** `ProductConfigurationResponse`, `*Response`, `error`

UpdateConfiguration updates transactional email settings for productID via
PUT /products/api/v1/product/configuration/{product_id}.

WARNING: This operation controls whether Hotmart sends transactional emails
to buyers. It never retries automatically and never follows HTTP redirects.

#### `type RateLimit` (struct)

```go
type RateLimit struct {
	// Limit is the maximum number of requests permitted in the current window
	// (RateLimit-Limit or X-RateLimit-Limit-Minute).
	Limit int
	// Remaining is the number of requests left in the current window
	// (RateLimit-Remaining or X-RateLimit-Remaining-Minute).
	Remaining int
	// Reset is the duration until the current rate limit window resets
	// (RateLimit-Reset, in seconds).
	Reset time.Duration
	// Present reports whether at least one valid RateLimit-* header was
	// included in the response.
	Present bool
}
```

RateLimit holds quota metadata parsed from Hotmart rate limit headers:
RateLimit-Limit (or X-RateLimit-Limit-Minute), RateLimit-Remaining (or
X-RateLimit-Remaining-Minute), and RateLimit-Reset.

**Campos:**

- `Limit` (`int`): Limit is the maximum number of requests permitted in the current window
- `Remaining` (`int`): Remaining is the number of requests left in the current window
- `Reset` (`time.Duration`): Reset is the duration until the current rate limit window resets
- `Present` (`bool`): Present reports whether at least one valid RateLimit-* header was

#### `type ReactivateSubscriptionRequest` (struct)

```go
type ReactivateSubscriptionRequest struct {
	// Charge specifies whether to trigger an immediate charge upon reactivation.
	// Required: must be non-nil.
	Charge *bool `json:"charge"`
}
```

ReactivateSubscriptionRequest configures [SubscriptionsService.Reactivate].
Charge is required and must be set explicitly (true or false) so callers
never trigger an unintended immediate charge by default.

**Campos:**

- `Charge` (`*bool`) — tag ``json:"charge"``: Charge specifies whether to trigger an immediate charge upon reactivation.

#### `type ReactivateSubscriptionsBatchRequest` (struct)

```go
type ReactivateSubscriptionsBatchRequest struct {
	// SubscriberCodes is the list of subscriber codes to reactivate.
	SubscriberCodes []string `json:"subscriber_code"`
	// Charge specifies whether to trigger an immediate charge upon reactivation.
	// Required: must be non-nil.
	Charge *bool `json:"charge"`
}
```

ReactivateSubscriptionsBatchRequest configures
[SubscriptionsService.ReactivateBatch]. Charge is required and must be set
explicitly (true or false).

**Campos:**

- `SubscriberCodes` (`[]string`) — tag ``json:"subscriber_code"``: SubscriberCodes is the list of subscriber codes to reactivate.
- `Charge` (`*bool`) — tag ``json:"charge"``: Charge specifies whether to trigger an immediate charge upon reactivation.

**Métodos:**

```go
func (r ReactivateSubscriptionsBatchRequest) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [ReactivateSubscriptionsBatchRequest] ensuring required
array fields marshal as [] instead of null without mutating the caller's
value.

#### `type RefundResponse` (struct)

```go
type RefundResponse struct {
	// Transaction is the refunded Hotmart transaction code.
	Transaction string `json:"transaction"`
	// Status is the updated transaction status.
	Status TransactionStatus `json:"status"`
}
```

RefundResponse represents the server response to [SalesService.Refund].

**Campos:**

- `Transaction` (`string`) — tag ``json:"transaction"``: Transaction is the refunded Hotmart transaction code.
- `Status` (`TransactionStatus`) — tag ``json:"status"``: Status is the updated transaction status.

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

Response holds metadata returned by an HTTP call to the Hotmart API.

**Campos:**

- `StatusCode` (`int`): StatusCode is the HTTP status code returned by the server.
- `Header` (`http.Header`): Header is a copy of the HTTP response headers.
- `RequestID` (`string`): RequestID is the request identifier returned by the server, if present.
- `RateLimit` (`RateLimit`): RateLimit holds quota metadata parsed from RateLimit-* response headers.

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

RetryPolicy configures automatic retries for transient failures on read-only
requests (GET, HEAD, OPTIONS). Write operations (POST, PUT, PATCH, DELETE)
never retry automatically.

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

#### `type SaleBuyer` (struct)

```go
type SaleBuyer struct {
	// Name is the buyer's full name.
	Name string `json:"name"`
	// UCode is the buyer's unique Hotmart identifier.
	UCode string `json:"ucode"`
	// Email is the buyer's email address.
	Email string `json:"email"`
}
```

SaleBuyer holds buyer details inside sales payloads.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the buyer's full name.
- `UCode` (`string`) — tag ``json:"ucode"``: UCode is the buyer's unique Hotmart identifier.
- `Email` (`string`) — tag ``json:"email"``: Email is the buyer's email address.

#### `type SaleCouponInfo` (struct)

```go
type SaleCouponInfo struct {
	// Type is the coupon discount type.
	Type string `json:"type"`
	// Code is the coupon code.
	Code string `json:"code"`
	// Value is the discount value.
	Value Decimal `json:"value"`
}
```

SaleCouponInfo describes a discount coupon applied to a sale.

**Campos:**

- `Type` (`string`) — tag ``json:"type"``: Type is the coupon discount type.
- `Code` (`string`) — tag ``json:"code"``: Code is the coupon code.
- `Value` (`Decimal`) — tag ``json:"value"``: Value is the discount value.

#### `type SaleOffer` (struct)

```go
type SaleOffer struct {
	// PaymentMode is the offer payment mode.
	PaymentMode string `json:"payment_mode"`
	// Code is the offer code.
	Code string `json:"code"`
}
```

SaleOffer identifies the offer used in a sale.

**Campos:**

- `PaymentMode` (`string`) — tag ``json:"payment_mode"``: PaymentMode is the offer payment mode.
- `Code` (`string`) — tag ``json:"code"``: Code is the offer code.

#### `type SaleParticipant` (struct)

```go
type SaleParticipant struct {
	// Role is the participant's role (for example, BUYER, PRODUCER, AFFILIATE).
	Role string `json:"role"`
	// User holds the participant's details.
	User SaleUserInfo `json:"user"`
}
```

SaleParticipant associates a role with a participant user in a sale.

**Campos:**

- `Role` (`string`) — tag ``json:"role"``: Role is the participant's role (for example, BUYER, PRODUCER, AFFILIATE).
- `User` (`SaleUserInfo`) — tag ``json:"user"``: User holds the participant's details.

#### `type SalePayment` (struct)

```go
type SalePayment struct {
	// Method is the payment method code.
	Method string `json:"method"`
	// InstallmentsNumber is the number of installments.
	InstallmentsNumber int `json:"installments_number"`
	// Type is the payment type (for example, CREDIT_CARD, PIX, BILLET).
	Type PaymentType `json:"type"`
}
```

SalePayment describes payment method and installment information for a sale.

**Campos:**

- `Method` (`string`) — tag ``json:"method"``: Method is the payment method code.
- `InstallmentsNumber` (`int`) — tag ``json:"installments_number"``: InstallmentsNumber is the number of installments.
- `Type` (`PaymentType`) — tag ``json:"type"``: Type is the payment type (for example, CREDIT_CARD, PIX, BILLET).

#### `type SaleProducer` (struct)

```go
type SaleProducer struct {
	// Name is the producer's name.
	Name string `json:"name"`
	// UCode is the producer's unique Hotmart identifier.
	UCode string `json:"ucode"`
}
```

SaleProducer holds producer or participant summary details.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the producer's name.
- `UCode` (`string`) — tag ``json:"ucode"``: UCode is the producer's unique Hotmart identifier.

#### `type SaleProductRef` (struct)

```go
type SaleProductRef struct {
	// ID is the numeric Hotmart product ID.
	ID int64 `json:"id"`
	// Name is the product name.
	Name string `json:"name"`
}
```

SaleProductRef identifies a product inside sales and subscription payloads.

**Campos:**

- `ID` (`int64`) — tag ``json:"id"``: ID is the numeric Hotmart product ID.
- `Name` (`string`) — tag ``json:"name"``: Name is the product name.

#### `type SalePurchase` (struct)

```go
type SalePurchase struct {
	// Transaction is the unique Hotmart transaction code.
	Transaction string `json:"transaction"`
	// OrderDate is when the order was created (Unix ms).
	OrderDate EpochMillis `json:"order_date"`
	// ApprovedDate is when the payment was approved (Unix ms).
	ApprovedDate EpochMillis `json:"approved_date"`
	// Status is the transaction status.
	Status TransactionStatus `json:"status"`
	// RecurrencyNumber is the recurrence cycle number for subscriptions.
	RecurrencyNumber int `json:"recurrency_number"`
	// IsSubscription reports whether the purchase is part of a subscription.
	IsSubscription bool `json:"is_subscription"`
	// CommissionAs indicates the caller's role in the transaction.
	CommissionAs CommissionRole `json:"commission_as"`
	// Price is the sale price.
	Price Money `json:"price"`
	// Payment describes the payment method and installments.
	Payment SalePayment `json:"payment"`
	// Tracking holds source tracking parameters.
	Tracking SaleTracking `json:"tracking"`
	// WarrantyExpireDate is when the warranty period expires (Unix ms).
	WarrantyExpireDate EpochMillis `json:"warranty_expire_date"`
	// Offer identifies the offer associated with the purchase.
	Offer SaleOffer `json:"offer"`
	// HotmartFee describes the Hotmart platform fees.
	HotmartFee PlatformFee `json:"hotmart_fee"`
}
```

SalePurchase contains transaction details for a sales history entry.

**Campos:**

- `Transaction` (`string`) — tag ``json:"transaction"``: Transaction is the unique Hotmart transaction code.
- `OrderDate` (`EpochMillis`) — tag ``json:"order_date"``: OrderDate is when the order was created (Unix ms).
- `ApprovedDate` (`EpochMillis`) — tag ``json:"approved_date"``: ApprovedDate is when the payment was approved (Unix ms).
- `Status` (`TransactionStatus`) — tag ``json:"status"``: Status is the transaction status.
- `RecurrencyNumber` (`int`) — tag ``json:"recurrency_number"``: RecurrencyNumber is the recurrence cycle number for subscriptions.
- `IsSubscription` (`bool`) — tag ``json:"is_subscription"``: IsSubscription reports whether the purchase is part of a subscription.
- `CommissionAs` (`CommissionRole`) — tag ``json:"commission_as"``: CommissionAs indicates the caller's role in the transaction.
- `Price` (`Money`) — tag ``json:"price"``: Price is the sale price.
- `Payment` (`SalePayment`) — tag ``json:"payment"``: Payment describes the payment method and installments.
- `Tracking` (`SaleTracking`) — tag ``json:"tracking"``: Tracking holds source tracking parameters.
- `WarrantyExpireDate` (`EpochMillis`) — tag ``json:"warranty_expire_date"``: WarrantyExpireDate is when the warranty period expires (Unix ms).
- `Offer` (`SaleOffer`) — tag ``json:"offer"``: Offer identifies the offer associated with the purchase.
- `HotmartFee` (`PlatformFee`) — tag ``json:"hotmart_fee"``: HotmartFee describes the Hotmart platform fees.

#### `type SaleTracking` (struct)

```go
type SaleTracking struct {
	// SourceSCK is the Hotmart sck tracking parameter.
	SourceSCK string `json:"source_sck"`
	// Source is the Hotmart src tracking parameter.
	Source string `json:"source"`
	// ExternalCode is an optional external tracking code.
	ExternalCode string `json:"external_code"`
}
```

SaleTracking holds UTM/SCK tracking parameters attached to a sale.

**Campos:**

- `SourceSCK` (`string`) — tag ``json:"source_sck"``: SourceSCK is the Hotmart sck tracking parameter.
- `Source` (`string`) — tag ``json:"source"``: Source is the Hotmart src tracking parameter.
- `ExternalCode` (`string`) — tag ``json:"external_code"``: ExternalCode is an optional external tracking code.

#### `type SaleUserInfo` (struct)

```go
type SaleUserInfo struct {
	// UCode is the user's unique Hotmart identifier.
	UCode string `json:"ucode"`
	// Locale is the user's locale.
	Locale string `json:"locale"`
	// Name is the user's full name.
	Name string `json:"name"`
	// TradeName is the user's trade name, if applicable.
	TradeName string `json:"trade_name"`
	// Cellphone is the user's mobile phone number.
	Cellphone string `json:"cellphone"`
	// Phone is the user's landline phone number.
	Phone string `json:"phone"`
	// Email is the user's email address.
	Email string `json:"email"`
	// Documents lists the user's identification documents.
	Documents []UserDocument `json:"documents"`
	// Address holds the user's postal address.
	Address UserAddress `json:"address"`
}
```

SaleUserInfo contains detailed participant profile information.

**Campos:**

- `UCode` (`string`) — tag ``json:"ucode"``: UCode is the user's unique Hotmart identifier.
- `Locale` (`string`) — tag ``json:"locale"``: Locale is the user's locale.
- `Name` (`string`) — tag ``json:"name"``: Name is the user's full name.
- `TradeName` (`string`) — tag ``json:"trade_name"``: TradeName is the user's trade name, if applicable.
- `Cellphone` (`string`) — tag ``json:"cellphone"``: Cellphone is the user's mobile phone number.
- `Phone` (`string`) — tag ``json:"phone"``: Phone is the user's landline phone number.
- `Email` (`string`) — tag ``json:"email"``: Email is the user's email address.
- `Documents` (`[]UserDocument`) — tag ``json:"documents"``: Documents lists the user's identification documents.
- `Address` (`UserAddress`) — tag ``json:"address"``: Address holds the user's postal address.

#### `type SalesCommissionsItem` (struct)

```go
type SalesCommissionsItem struct {
	// Transaction is the Hotmart transaction code.
	Transaction string `json:"transaction"`
	// Product identifies the purchased product.
	Product SaleProductRef `json:"product"`
	// ExchangeRateCurrencyPayout is the currency conversion rate for payout.
	ExchangeRateCurrencyPayout Decimal `json:"exchange_rate_currency_payout"`
	// Commissions lists the individual commission entries.
	Commissions []CommissionEntry `json:"commissions"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

SalesCommissionsItem represents commissions for a single transaction.

**Campos:**

- `Transaction` (`string`) — tag ``json:"transaction"``: Transaction is the Hotmart transaction code.
- `Product` (`SaleProductRef`) — tag ``json:"product"``: Product identifies the purchased product.
- `ExchangeRateCurrencyPayout` (`Decimal`) — tag ``json:"exchange_rate_currency_payout"``: ExchangeRateCurrencyPayout is the currency conversion rate for payout.
- `Commissions` (`[]CommissionEntry`) — tag ``json:"commissions"``: Commissions lists the individual commission entries.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (s SalesCommissionsItem) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [SalesCommissionsItem] fields merged with unknown fields preserved in Extra.

```go
func (s *SalesCommissionsItem) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [SalesCommissionsItem] fields and preserves unknown JSON keys in Extra.

#### `type SalesCommissionsOptions` (struct)

```go
type SalesCommissionsOptions struct {
	// ListOptions configures max_results, page_token, and select.
	ListOptions
	// ProductID filters by numeric product ID.
	ProductID int64
	// StartDate filters sales from this UTC timestamp (Unix ms).
	StartDate EpochMillis
	// EndDate filters sales up to this UTC timestamp (Unix ms).
	EndDate EpochMillis
	// Transaction filters by transaction code.
	Transaction string
	// CommissionAs filters by commission role.
	CommissionAs CommissionRole
	// TransactionStatus filters by transaction status.
	TransactionStatus TransactionStatus
}
```

SalesCommissionsOptions configures filters for [SalesService.Commissions].

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions configures max_results, page_token, and select.
- `ProductID` (`int64`): ProductID filters by numeric product ID.
- `StartDate` (`EpochMillis`): StartDate filters sales from this UTC timestamp (Unix ms).
- `EndDate` (`EpochMillis`): EndDate filters sales up to this UTC timestamp (Unix ms).
- `Transaction` (`string`): Transaction filters by transaction code.
- `CommissionAs` (`CommissionRole`): CommissionAs filters by commission role.
- `TransactionStatus` (`TransactionStatus`): TransactionStatus filters by transaction status.

#### `type SalesHistoryItem` (struct)

```go
type SalesHistoryItem struct {
	// Product identifies the purchased product.
	Product SaleProductRef `json:"product"`
	// Buyer holds buyer details.
	Buyer SaleBuyer `json:"buyer"`
	// Producer holds producer details.
	Producer SaleProducer `json:"producer"`
	// Purchase holds transaction and payment details.
	Purchase SalePurchase `json:"purchase"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

SalesHistoryItem represents a single entry returned by [SalesService.History].

**Campos:**

- `Product` (`SaleProductRef`) — tag ``json:"product"``: Product identifies the purchased product.
- `Buyer` (`SaleBuyer`) — tag ``json:"buyer"``: Buyer holds buyer details.
- `Producer` (`SaleProducer`) — tag ``json:"producer"``: Producer holds producer details.
- `Purchase` (`SalePurchase`) — tag ``json:"purchase"``: Purchase holds transaction and payment details.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (s SalesHistoryItem) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [SalesHistoryItem] fields merged with unknown fields preserved in Extra.

```go
func (s *SalesHistoryItem) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [SalesHistoryItem] fields and preserves unknown JSON keys in Extra.

#### `type SalesHistoryOptions` (struct)

```go
type SalesHistoryOptions struct {
	// ListOptions configures max_results, page_token, and select.
	ListOptions
	// ProductID filters by numeric product ID.
	ProductID int64
	// StartDate filters sales from this UTC timestamp (Unix ms).
	StartDate EpochMillis
	// EndDate filters sales up to this UTC timestamp (Unix ms).
	EndDate EpochMillis
	// SalesSource filters by src tracking parameter.
	SalesSource string
	// Transaction filters by transaction code.
	Transaction string
	// BuyerName filters by buyer name.
	BuyerName string
	// BuyerEmail filters by buyer email.
	BuyerEmail string
	// TransactionStatus filters by transaction status.
	TransactionStatus TransactionStatus
	// PaymentType filters by payment type.
	PaymentType PaymentType
	// OfferCode filters by offer code.
	OfferCode string
	// CommissionAs filters by commission role.
	CommissionAs CommissionRole
}
```

SalesHistoryOptions configures filters and pagination for
[SalesService.History] and [SalesService.AllHistory].

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions configures max_results, page_token, and select.
- `ProductID` (`int64`): ProductID filters by numeric product ID.
- `StartDate` (`EpochMillis`): StartDate filters sales from this UTC timestamp (Unix ms).
- `EndDate` (`EpochMillis`): EndDate filters sales up to this UTC timestamp (Unix ms).
- `SalesSource` (`string`): SalesSource filters by src tracking parameter.
- `Transaction` (`string`): Transaction filters by transaction code.
- `BuyerName` (`string`): BuyerName filters by buyer name.
- `BuyerEmail` (`string`): BuyerEmail filters by buyer email.
- `TransactionStatus` (`TransactionStatus`): TransactionStatus filters by transaction status.
- `PaymentType` (`PaymentType`): PaymentType filters by payment type.
- `OfferCode` (`string`): OfferCode filters by offer code.
- `CommissionAs` (`CommissionRole`): CommissionAs filters by commission role.

#### `type SalesPriceDetailsItem` (struct)

```go
type SalesPriceDetailsItem struct {
	// Transaction is the Hotmart transaction code.
	Transaction string `json:"transaction"`
	// Product identifies the purchased product.
	Product SaleProductRef `json:"product"`
	// Base is the base product price.
	Base Money `json:"base"`
	// Total is the total amount charged to the buyer.
	Total Money `json:"total"`
	// VAT is the value-added tax amount.
	VAT Money `json:"vat"`
	// Fee is the platform fee amount.
	Fee Money `json:"fee"`
	// Coupon holds coupon discount details, if any.
	Coupon SaleCouponInfo `json:"coupon"`
	// RealConversionRate is the currency conversion rate applied.
	RealConversionRate Decimal `json:"real_conversion_rate"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

SalesPriceDetailsItem represents the price, tax, and fee breakdown of a sale.

**Campos:**

- `Transaction` (`string`) — tag ``json:"transaction"``: Transaction is the Hotmart transaction code.
- `Product` (`SaleProductRef`) — tag ``json:"product"``: Product identifies the purchased product.
- `Base` (`Money`) — tag ``json:"base"``: Base is the base product price.
- `Total` (`Money`) — tag ``json:"total"``: Total is the total amount charged to the buyer.
- `VAT` (`Money`) — tag ``json:"vat"``: VAT is the value-added tax amount.
- `Fee` (`Money`) — tag ``json:"fee"``: Fee is the platform fee amount.
- `Coupon` (`SaleCouponInfo`) — tag ``json:"coupon"``: Coupon holds coupon discount details, if any.
- `RealConversionRate` (`Decimal`) — tag ``json:"real_conversion_rate"``: RealConversionRate is the currency conversion rate applied.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (s SalesPriceDetailsItem) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [SalesPriceDetailsItem] fields merged with unknown fields preserved in Extra.

```go
func (s *SalesPriceDetailsItem) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [SalesPriceDetailsItem] fields and preserves unknown JSON keys in Extra.

#### `type SalesPriceDetailsOptions` (struct)

```go
type SalesPriceDetailsOptions struct {
	// ListOptions configures max_results, page_token, and select.
	ListOptions
	// ProductID filters by numeric product ID.
	ProductID int64
	// StartDate filters sales from this UTC timestamp (Unix ms).
	StartDate EpochMillis
	// EndDate filters sales up to this UTC timestamp (Unix ms).
	EndDate EpochMillis
	// Transaction filters by transaction code.
	Transaction string
	// PaymentType filters by payment type.
	PaymentType PaymentType
	// TransactionStatus filters by transaction status.
	TransactionStatus TransactionStatus
}
```

SalesPriceDetailsOptions configures filters for [SalesService.PriceDetails].

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions configures max_results, page_token, and select.
- `ProductID` (`int64`): ProductID filters by numeric product ID.
- `StartDate` (`EpochMillis`): StartDate filters sales from this UTC timestamp (Unix ms).
- `EndDate` (`EpochMillis`): EndDate filters sales up to this UTC timestamp (Unix ms).
- `Transaction` (`string`): Transaction filters by transaction code.
- `PaymentType` (`PaymentType`): PaymentType filters by payment type.
- `TransactionStatus` (`TransactionStatus`): TransactionStatus filters by transaction status.

#### `type SalesService` (struct)

```go
type SalesService struct {
	// client is the parent Hotmart API client.
	client *Client
}
```

SalesService provides operations on Hotmart sales, participants,
commissions, price details, refunds, and billets.

**Métodos:**

```go
func (s *SalesService) AllHistory(ctx context.Context, opts SalesHistoryOptions) iter.Seq2[SalesHistoryItem, error]
```

- **Parâmetros:** `ctx context.Context`, `opts SalesHistoryOptions`
- **Retornos:** `iter.Seq2[SalesHistoryItem, error]`

AllHistory iterates over all pages of sales history.

```go
func (s *SalesService) Commissions(ctx context.Context, opts SalesCommissionsOptions) (Page[SalesCommissionsItem], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts SalesCommissionsOptions`
- **Retornos:** `Page[SalesCommissionsItem]`, `*Response`, `error`

Commissions retrieves sales commissions via
GET /payments/api/v1/sales/commissions.

```go
func (s *SalesService) GenerateBillet(ctx context.Context, transaction string, req GenerateBilletRequest) (GenerateBilletResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `transaction string`, `req GenerateBilletRequest`
- **Retornos:** `GenerateBilletResponse`, `*Response`, `error`

GenerateBillet generates a new bank slip (boleto) for transaction via
PUT /payments/api/v1/sales/{transaction}/billet.

WARNING: This operation creates a financial payment instrument. It never
retries automatically after failure and never follows HTTP redirects.

```go
func (s *SalesService) History(ctx context.Context, opts SalesHistoryOptions) (Page[SalesHistoryItem], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts SalesHistoryOptions`
- **Retornos:** `Page[SalesHistoryItem]`, `*Response`, `error`

History retrieves a single page of sales history via
GET /payments/api/v1/sales/history. Heavy queries without a narrow date
window may receive HTTP 502 from Hotmart's 30-second database timeout.

```go
func (s *SalesService) PriceDetails(ctx context.Context, opts SalesPriceDetailsOptions) (Page[SalesPriceDetailsItem], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts SalesPriceDetailsOptions`
- **Retornos:** `Page[SalesPriceDetailsItem]`, `*Response`, `error`

PriceDetails retrieves price, fee, and tax breakdowns via
GET /payments/api/v1/sales/price/details.

```go
func (s *SalesService) Refund(ctx context.Context, transactionCode string) (RefundResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `transactionCode string`
- **Retornos:** `RefundResponse`, `*Response`, `error`

Refund requests a refund for transactionCode via
PUT /payments/api/v1/sales/{transaction_code}/refund.

WARNING: This operation moves money and notifies the buyer. It never retries
automatically after failure and never follows HTTP redirects.

```go
func (s *SalesService) Summary(ctx context.Context, opts SalesSummaryOptions) (Page[SalesSummaryItem], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts SalesSummaryOptions`
- **Retornos:** `Page[SalesSummaryItem]`, `*Response`, `error`

Summary retrieves sales totals grouped by currency via
GET /payments/api/v1/sales/summary.

```go
func (s *SalesService) Users(ctx context.Context, opts SalesUsersOptions) (Page[SalesUsersItem], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts SalesUsersOptions`
- **Retornos:** `Page[SalesUsersItem]`, `*Response`, `error`

Users retrieves sale participants via GET /payments/api/v1/sales/users.

#### `type SalesSummaryItem` (struct)

```go
type SalesSummaryItem struct {
	// TotalItems is the count of sales in this currency group.
	TotalItems int `json:"total_items"`
	// TotalValue is the total monetary value for this currency group.
	TotalValue Money `json:"total_value"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

SalesSummaryItem represents a currency-grouped sales summary entry.

**Campos:**

- `TotalItems` (`int`) — tag ``json:"total_items"``: TotalItems is the count of sales in this currency group.
- `TotalValue` (`Money`) — tag ``json:"total_value"``: TotalValue is the total monetary value for this currency group.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (s SalesSummaryItem) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [SalesSummaryItem] fields merged with unknown fields preserved in Extra.

```go
func (s *SalesSummaryItem) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [SalesSummaryItem] fields and preserves unknown JSON keys in Extra.

#### `type SalesSummaryOptions` (struct)

```go
type SalesSummaryOptions struct {
	// ListOptions configures max_results, page_token, and select.
	ListOptions
	// ProductID filters by numeric product ID.
	ProductID int64
	// StartDate filters sales from this UTC timestamp (Unix ms).
	StartDate EpochMillis
	// EndDate filters sales up to this UTC timestamp (Unix ms).
	EndDate EpochMillis
	// SalesSource filters by src tracking parameter.
	SalesSource string
	// Transaction filters by transaction code.
	Transaction string
	// AffiliateName filters by affiliate name.
	AffiliateName string
	// PaymentType filters by payment type.
	PaymentType PaymentType
	// OfferCode filters by offer code.
	OfferCode string
	// TransactionStatus filters by transaction status.
	TransactionStatus TransactionStatus
}
```

SalesSummaryOptions configures filters for [SalesService.Summary].

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions configures max_results, page_token, and select.
- `ProductID` (`int64`): ProductID filters by numeric product ID.
- `StartDate` (`EpochMillis`): StartDate filters sales from this UTC timestamp (Unix ms).
- `EndDate` (`EpochMillis`): EndDate filters sales up to this UTC timestamp (Unix ms).
- `SalesSource` (`string`): SalesSource filters by src tracking parameter.
- `Transaction` (`string`): Transaction filters by transaction code.
- `AffiliateName` (`string`): AffiliateName filters by affiliate name.
- `PaymentType` (`PaymentType`): PaymentType filters by payment type.
- `OfferCode` (`string`): OfferCode filters by offer code.
- `TransactionStatus` (`TransactionStatus`): TransactionStatus filters by transaction status.

#### `type SalesUsersItem` (struct)

```go
type SalesUsersItem struct {
	// Transaction is the Hotmart transaction code.
	Transaction string `json:"transaction"`
	// Product identifies the purchased product.
	Product SaleProductRef `json:"product"`
	// Users lists the participants involved in the sale.
	Users []SaleParticipant `json:"users"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

SalesUsersItem represents a transaction and its participants.

**Campos:**

- `Transaction` (`string`) — tag ``json:"transaction"``: Transaction is the Hotmart transaction code.
- `Product` (`SaleProductRef`) — tag ``json:"product"``: Product identifies the purchased product.
- `Users` (`[]SaleParticipant`) — tag ``json:"users"``: Users lists the participants involved in the sale.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (s SalesUsersItem) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [SalesUsersItem] fields merged with unknown fields preserved in Extra.

```go
func (s *SalesUsersItem) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [SalesUsersItem] fields and preserves unknown JSON keys in Extra.

#### `type SalesUsersOptions` (struct)

```go
type SalesUsersOptions struct {
	// ListOptions configures max_results, page_token, and select.
	ListOptions
	// ProductID filters by numeric product ID.
	ProductID int64
	// StartDate filters sales from this UTC timestamp (Unix ms).
	StartDate EpochMillis
	// EndDate filters sales up to this UTC timestamp (Unix ms).
	EndDate EpochMillis
	// SalesSource filters by src tracking parameter.
	SalesSource string
	// Transaction filters by transaction code.
	Transaction string
	// BuyerEmail filters by buyer email.
	BuyerEmail string
	// BuyerName filters by buyer name.
	BuyerName string
	// CommissionAs filters by commission role.
	CommissionAs CommissionRole
	// TransactionStatus filters by transaction status.
	TransactionStatus TransactionStatus
}
```

SalesUsersOptions configures filters for [SalesService.Users].

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions configures max_results, page_token, and select.
- `ProductID` (`int64`): ProductID filters by numeric product ID.
- `StartDate` (`EpochMillis`): StartDate filters sales from this UTC timestamp (Unix ms).
- `EndDate` (`EpochMillis`): EndDate filters sales up to this UTC timestamp (Unix ms).
- `SalesSource` (`string`): SalesSource filters by src tracking parameter.
- `Transaction` (`string`): Transaction filters by transaction code.
- `BuyerEmail` (`string`): BuyerEmail filters by buyer email.
- `BuyerName` (`string`): BuyerName filters by buyer name.
- `CommissionAs` (`CommissionRole`): CommissionAs filters by commission role.
- `TransactionStatus` (`TransactionStatus`): TransactionStatus filters by transaction status.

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

#### `type ShipmentStatusRequest` (struct)

```go
type ShipmentStatusRequest struct {
	// Transaction is the Hotmart transaction code.
	Transaction string `json:"transaction"`
	// Status is the new shipment logistics status.
	Status string `json:"status"`
	// OccurredAt is the optional status transition timestamp (Unix ms).
	OccurredAt *EpochMillis `json:"occurred_at,omitempty"`
	// Description is an optional human-readable status note.
	Description string `json:"description,omitempty"`
}
```

ShipmentStatusRequest configures
[PhysicalProductsService.UpdateShipmentStatus].

**Campos:**

- `Transaction` (`string`) — tag ``json:"transaction"``: Transaction is the Hotmart transaction code.
- `Status` (`string`) — tag ``json:"status"``: Status is the new shipment logistics status.
- `OccurredAt` (`*EpochMillis`) — tag ``json:"occurred_at,omitempty"``: OccurredAt is the optional status transition timestamp (Unix ms).
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description is an optional human-readable status note.

#### `type ShipmentStatusResponse` (struct)

```go
type ShipmentStatusResponse struct {
	// Transaction is the Hotmart transaction code.
	Transaction string `json:"transaction"`
	// Status is the recorded logistics status.
	Status string `json:"status"`
}
```

ShipmentStatusResponse represents the recorded shipment status.

**Campos:**

- `Transaction` (`string`) — tag ``json:"transaction"``: Transaction is the Hotmart transaction code.
- `Status` (`string`) — tag ``json:"status"``: Status is the recorded logistics status.

#### `type ShipmentTrackingEvent` (struct)

```go
type ShipmentTrackingEvent struct {
	// Status is the tracking event status.
	Status string `json:"status"`
	// Description is the event description.
	Description string `json:"description,omitempty"`
	// Location is the checkpoint location.
	Location string `json:"location,omitempty"`
	// OccurredAt is when the event occurred (Unix ms).
	OccurredAt *EpochMillis `json:"occurred_at,omitempty"`
}
```

ShipmentTrackingEvent represents a single carrier tracking checkpoint.

**Campos:**

- `Status` (`string`) — tag ``json:"status"``: Status is the tracking event status.
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description is the event description.
- `Location` (`string`) — tag ``json:"location,omitempty"``: Location is the checkpoint location.
- `OccurredAt` (`*EpochMillis`) — tag ``json:"occurred_at,omitempty"``: OccurredAt is when the event occurred (Unix ms).

#### `type ShipmentTrackingRequest` (struct)

```go
type ShipmentTrackingRequest struct {
	// Transaction is the Hotmart transaction code.
	Transaction string `json:"transaction"`
	// Carrier is the optional shipping carrier name.
	Carrier string `json:"carrier,omitempty"`
	// TrackingCode is the shipment tracking number.
	TrackingCode string `json:"tracking_code"`
	// TrackingURL is the optional carrier tracking URL.
	TrackingURL string `json:"tracking_url,omitempty"`
	// Events lists carrier tracking checkpoints.
	Events []ShipmentTrackingEvent `json:"events,omitempty"`
}
```

ShipmentTrackingRequest configures
[PhysicalProductsService.SendShipmentTracking].

**Campos:**

- `Transaction` (`string`) — tag ``json:"transaction"``: Transaction is the Hotmart transaction code.
- `Carrier` (`string`) — tag ``json:"carrier,omitempty"``: Carrier is the optional shipping carrier name.
- `TrackingCode` (`string`) — tag ``json:"tracking_code"``: TrackingCode is the shipment tracking number.
- `TrackingURL` (`string`) — tag ``json:"tracking_url,omitempty"``: TrackingURL is the optional carrier tracking URL.
- `Events` (`[]ShipmentTrackingEvent`) — tag ``json:"events,omitempty"``: Events lists carrier tracking checkpoints.

#### `type ShipmentTrackingResponse` (struct)

```go
type ShipmentTrackingResponse struct {
	// Transaction is the Hotmart transaction code.
	Transaction string `json:"transaction"`
	// TrackingCode is the shipment tracking number.
	TrackingCode string `json:"tracking_code"`
	// Status is the tracking update status.
	Status string `json:"status"`
}
```

ShipmentTrackingResponse represents the recorded shipment tracking update.

**Campos:**

- `Transaction` (`string`) — tag ``json:"transaction"``: Transaction is the Hotmart transaction code.
- `TrackingCode` (`string`) — tag ``json:"tracking_code"``: TrackingCode is the shipment tracking number.
- `Status` (`string`) — tag ``json:"status"``: Status is the tracking update status.

#### `type SubscriptionBatchFailure` (struct)

```go
type SubscriptionBatchFailure struct {
	// SubscriberCode is the subscriber code that failed.
	SubscriberCode string `json:"subscriber_code"`
	// Error is the error code for this item.
	Error string `json:"error"`
	// Message is the human-readable failure reason.
	Message string `json:"message"`
}
```

SubscriptionBatchFailure represents a single failed item in a batch
subscription operation.

**Campos:**

- `SubscriberCode` (`string`) — tag ``json:"subscriber_code"``: SubscriberCode is the subscriber code that failed.
- `Error` (`string`) — tag ``json:"error"``: Error is the error code for this item.
- `Message` (`string`) — tag ``json:"message"``: Message is the human-readable failure reason.

#### `type SubscriptionBatchResponse` (struct)

```go
type SubscriptionBatchResponse struct {
	// SuccessSubscriptions lists subscriptions that succeeded.
	SuccessSubscriptions []SubscriptionBatchSuccess `json:"success_subscriptions"`
	// FailSubscriptions lists subscriptions that failed with per-item errors.
	FailSubscriptions []SubscriptionBatchFailure `json:"fail_subscriptions"`
}
```

SubscriptionBatchResponse returns per-item results for batch subscription
operations, separating successes and failures.

**Campos:**

- `SuccessSubscriptions` (`[]SubscriptionBatchSuccess`) — tag ``json:"success_subscriptions"``: SuccessSubscriptions lists subscriptions that succeeded.
- `FailSubscriptions` (`[]SubscriptionBatchFailure`) — tag ``json:"fail_subscriptions"``: FailSubscriptions lists subscriptions that failed with per-item errors.

#### `type SubscriptionBatchSuccess` (struct)

```go
type SubscriptionBatchSuccess struct {
	// SubscriberCode is the subscriber code that succeeded.
	SubscriberCode string `json:"subscriber_code"`
	// Status is the resulting subscription status.
	Status SubscriptionStatus `json:"status"`
}
```

SubscriptionBatchSuccess represents a single successful item in a batch
subscription operation.

**Campos:**

- `SubscriberCode` (`string`) — tag ``json:"subscriber_code"``: SubscriberCode is the subscriber code that succeeded.
- `Status` (`SubscriptionStatus`) — tag ``json:"status"``: Status is the resulting subscription status.

#### `type SubscriptionItem` (struct)

```go
type SubscriptionItem struct {
	// SubscriberCode is the unique subscriber code.
	SubscriberCode string `json:"subscriber_code"`
	// SubscriptionID is the numeric subscription ID.
	SubscriptionID int64 `json:"subscription_id"`
	// Status is the current subscription status.
	Status SubscriptionStatus `json:"status"`
	// AccessionDate is when the subscription started (Unix ms).
	AccessionDate EpochMillis `json:"accession_date"`
	// EndAccessionDate is when the subscription ended, if applicable (Unix ms).
	EndAccessionDate EpochMillis `json:"end_accession_date"`
	// RequestDate is when the subscription was requested (Unix ms).
	RequestDate EpochMillis `json:"request_date"`
	// DateNextCharge is the scheduled next billing date (Unix ms).
	DateNextCharge EpochMillis `json:"date_next_charge"`
	// Trial reports whether the subscription is in a trial period.
	Trial bool `json:"trial"`
	// Plan describes the subscribed plan.
	Plan SubscriptionPlan `json:"plan"`
	// Product identifies the subscribed product.
	Product SaleProductRef `json:"product"`
	// Price is the subscription price.
	Price Money `json:"price"`
	// Subscriber holds subscriber identity details.
	Subscriber SubscriptionSubscriber `json:"subscriber"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

SubscriptionItem represents a subscription returned by
[SubscriptionsService.List].

**Campos:**

- `SubscriberCode` (`string`) — tag ``json:"subscriber_code"``: SubscriberCode is the unique subscriber code.
- `SubscriptionID` (`int64`) — tag ``json:"subscription_id"``: SubscriptionID is the numeric subscription ID.
- `Status` (`SubscriptionStatus`) — tag ``json:"status"``: Status is the current subscription status.
- `AccessionDate` (`EpochMillis`) — tag ``json:"accession_date"``: AccessionDate is when the subscription started (Unix ms).
- `EndAccessionDate` (`EpochMillis`) — tag ``json:"end_accession_date"``: EndAccessionDate is when the subscription ended, if applicable (Unix ms).
- `RequestDate` (`EpochMillis`) — tag ``json:"request_date"``: RequestDate is when the subscription was requested (Unix ms).
- `DateNextCharge` (`EpochMillis`) — tag ``json:"date_next_charge"``: DateNextCharge is the scheduled next billing date (Unix ms).
- `Trial` (`bool`) — tag ``json:"trial"``: Trial reports whether the subscription is in a trial period.
- `Plan` (`SubscriptionPlan`) — tag ``json:"plan"``: Plan describes the subscribed plan.
- `Product` (`SaleProductRef`) — tag ``json:"product"``: Product identifies the subscribed product.
- `Price` (`Money`) — tag ``json:"price"``: Price is the subscription price.
- `Subscriber` (`SubscriptionSubscriber`) — tag ``json:"subscriber"``: Subscriber holds subscriber identity details.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (s SubscriptionItem) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [SubscriptionItem] fields merged with unknown fields preserved in Extra.

```go
func (s *SubscriptionItem) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [SubscriptionItem] fields and preserves unknown JSON keys in Extra.

#### `type SubscriptionPlan` (struct)

```go
type SubscriptionPlan struct {
	// ID is the numeric plan ID.
	ID int64 `json:"id"`
	// Name is the plan name.
	Name string `json:"name"`
	// RecurrencyPeriod is the billing period in days.
	RecurrencyPeriod int `json:"recurrency_period"`
	// MaxChargeCycles is the maximum number of billing cycles.
	MaxChargeCycles int `json:"max_charge_cycles"`
	// OfferCode is the plan offer code.
	OfferCode string `json:"offer_code"`
}
```

SubscriptionPlan describes a subscription plan attached to a subscriber.

**Campos:**

- `ID` (`int64`) — tag ``json:"id"``: ID is the numeric plan ID.
- `Name` (`string`) — tag ``json:"name"``: Name is the plan name.
- `RecurrencyPeriod` (`int`) — tag ``json:"recurrency_period"``: RecurrencyPeriod is the billing period in days.
- `MaxChargeCycles` (`int`) — tag ``json:"max_charge_cycles"``: MaxChargeCycles is the maximum number of billing cycles.
- `OfferCode` (`string`) — tag ``json:"offer_code"``: OfferCode is the plan offer code.

#### `type SubscriptionPurchase` (struct)

```go
type SubscriptionPurchase struct {
	// Transaction is the Hotmart transaction code.
	Transaction string `json:"transaction"`
	// ApprovedDate is when the charge was approved (Unix ms).
	ApprovedDate EpochMillis `json:"approved_date"`
	// PaymentEngine is the payment engine name.
	PaymentEngine string `json:"payment_engine"`
	// Status is the transaction status.
	Status TransactionStatus `json:"status"`
	// Price is the charge amount.
	Price Money `json:"price"`
	// PaymentType is the payment type.
	PaymentType PaymentType `json:"payment_type"`
	// PaymentMethod is the payment method code.
	PaymentMethod string `json:"payment_method"`
	// RecurrencyNumber is the recurrence cycle number.
	RecurrencyNumber int `json:"recurrency_number"`
	// UnderWarranty reports whether the purchase is still under warranty.
	UnderWarranty bool `json:"under_warranty"`
	// PurchaseSubscription reports whether this purchase belongs to a subscription.
	PurchaseSubscription bool `json:"purchase_subscription"`
}
```

SubscriptionPurchase represents a single charge/purchase for a subscriber.

**Campos:**

- `Transaction` (`string`) — tag ``json:"transaction"``: Transaction is the Hotmart transaction code.
- `ApprovedDate` (`EpochMillis`) — tag ``json:"approved_date"``: ApprovedDate is when the charge was approved (Unix ms).
- `PaymentEngine` (`string`) — tag ``json:"payment_engine"``: PaymentEngine is the payment engine name.
- `Status` (`TransactionStatus`) — tag ``json:"status"``: Status is the transaction status.
- `Price` (`Money`) — tag ``json:"price"``: Price is the charge amount.
- `PaymentType` (`PaymentType`) — tag ``json:"payment_type"``: PaymentType is the payment type.
- `PaymentMethod` (`string`) — tag ``json:"payment_method"``: PaymentMethod is the payment method code.
- `RecurrencyNumber` (`int`) — tag ``json:"recurrency_number"``: RecurrencyNumber is the recurrence cycle number.
- `UnderWarranty` (`bool`) — tag ``json:"under_warranty"``: UnderWarranty reports whether the purchase is still under warranty.
- `PurchaseSubscription` (`bool`) — tag ``json:"purchase_subscription"``: PurchaseSubscription reports whether this purchase belongs to a subscription.

#### `type SubscriptionRecurrency` (struct)

```go
type SubscriptionRecurrency struct {
	// Number is the recurrence cycle number.
	Number int `json:"number"`
	// RequestDate is when the recurrence was requested (Unix ms).
	RequestDate EpochMillis `json:"request_date"`
	// TransactionNumber is the transaction code for the recurrence.
	TransactionNumber string `json:"transaction_number"`
	// BillingType is the billing type for the recurrence.
	BillingType string `json:"billing_type"`
	// Status is the recurrence status.
	Status string `json:"status"`
}
```

SubscriptionRecurrency summarizes the latest recurrence cycle of a
subscription.

**Campos:**

- `Number` (`int`) — tag ``json:"number"``: Number is the recurrence cycle number.
- `RequestDate` (`EpochMillis`) — tag ``json:"request_date"``: RequestDate is when the recurrence was requested (Unix ms).
- `TransactionNumber` (`string`) — tag ``json:"transaction_number"``: TransactionNumber is the transaction code for the recurrence.
- `BillingType` (`string`) — tag ``json:"billing_type"``: BillingType is the billing type for the recurrence.
- `Status` (`string`) — tag ``json:"status"``: Status is the recurrence status.

#### `type SubscriptionShopper` (struct)

```go
type SubscriptionShopper struct {
	// Email is the shopper's email address.
	Email string `json:"email"`
	// Phone is the shopper's phone number.
	Phone string `json:"phone"`
}
```

SubscriptionShopper holds shopper contact details returned on subscription
state changes.

**Campos:**

- `Email` (`string`) — tag ``json:"email"``: Email is the shopper's email address.
- `Phone` (`string`) — tag ``json:"phone"``: Phone is the shopper's phone number.

#### `type SubscriptionStatus` (named)

```go
type SubscriptionStatus string
```

SubscriptionStatus represents a Hotmart subscription status. Unknown values
returned by the API are preserved as-is.

Note on Hotmart spellings: REST endpoints use double-L and SELLER
(CANCELLED_BY_CUSTOMER, CANCELLED_BY_SELLER, CANCELLED_BY_ADMIN), whereas
Webhooks v2.0.0 use single-L and VENDOR (CANCELED_BY_CUSTOMER,
CANCELED_BY_VENDOR, CANCELED_BY_ADMIN). Both sets of constants are provided.

#### `type SubscriptionStatusResponse` (struct)

```go
type SubscriptionStatusResponse struct {
	// Status is the resulting subscription status.
	Status SubscriptionStatus `json:"status"`
	// SubscriberCode is the subscriber code.
	SubscriberCode string `json:"subscriber_code"`
	// CreationDate is when the subscription was created (Unix ms).
	CreationDate EpochMillis `json:"creation_date"`
	// CurrentRecurrency is the current recurrence cycle number.
	CurrentRecurrency int `json:"current_recurrency"`
	// DateLastRecurrency is the date of the last recurrence (Unix ms).
	DateLastRecurrency EpochMillis `json:"date_last_recurrency"`
	// DateNextCharge is the next scheduled billing date (Unix ms).
	DateNextCharge EpochMillis `json:"date_next_charge"`
	// DueDay is the monthly billing day.
	DueDay int `json:"due_day"`
	// TrialPeriod is the trial period duration in days.
	TrialPeriod int `json:"trial_period"`
	// IntervalTypeBetweenCharges is the billing interval unit (for example, DAY, MONTH).
	IntervalTypeBetweenCharges string `json:"interval_type_between_charges"`
	// IntervalBetweenCharges is the number of interval units between charges.
	IntervalBetweenCharges int `json:"interval_between_charges"`
	// MaxChargeCycles is the maximum number of charge cycles.
	MaxChargeCycles int `json:"max_charge_cycles"`
	// ActivationDate is when the subscription was activated (Unix ms).
	ActivationDate EpochMillis `json:"activation_date"`
	// Shopper holds shopper contact details.
	Shopper SubscriptionShopper `json:"shopper"`
	// FailSubscriptions lists any failed subscription entries returned inline.
	FailSubscriptions []SubscriptionBatchFailure `json:"fail_subscriptions"`
	// SuccessSubscriptions lists any succeeded subscription entries returned inline.
	SuccessSubscriptions []SubscriptionBatchSuccess `json:"success_subscriptions"`
}
```

SubscriptionStatusResponse represents the server response to
[SubscriptionsService.Cancel] or [SubscriptionsService.Reactivate].

**Campos:**

- `Status` (`SubscriptionStatus`) — tag ``json:"status"``: Status is the resulting subscription status.
- `SubscriberCode` (`string`) — tag ``json:"subscriber_code"``: SubscriberCode is the subscriber code.
- `CreationDate` (`EpochMillis`) — tag ``json:"creation_date"``: CreationDate is when the subscription was created (Unix ms).
- `CurrentRecurrency` (`int`) — tag ``json:"current_recurrency"``: CurrentRecurrency is the current recurrence cycle number.
- `DateLastRecurrency` (`EpochMillis`) — tag ``json:"date_last_recurrency"``: DateLastRecurrency is the date of the last recurrence (Unix ms).
- `DateNextCharge` (`EpochMillis`) — tag ``json:"date_next_charge"``: DateNextCharge is the next scheduled billing date (Unix ms).
- `DueDay` (`int`) — tag ``json:"due_day"``: DueDay is the monthly billing day.
- `TrialPeriod` (`int`) — tag ``json:"trial_period"``: TrialPeriod is the trial period duration in days.
- `IntervalTypeBetweenCharges` (`string`) — tag ``json:"interval_type_between_charges"``: IntervalTypeBetweenCharges is the billing interval unit (for example, DAY, MONTH).
- `IntervalBetweenCharges` (`int`) — tag ``json:"interval_between_charges"``: IntervalBetweenCharges is the number of interval units between charges.
- `MaxChargeCycles` (`int`) — tag ``json:"max_charge_cycles"``: MaxChargeCycles is the maximum number of charge cycles.
- `ActivationDate` (`EpochMillis`) — tag ``json:"activation_date"``: ActivationDate is when the subscription was activated (Unix ms).
- `Shopper` (`SubscriptionShopper`) — tag ``json:"shopper"``: Shopper holds shopper contact details.
- `FailSubscriptions` (`[]SubscriptionBatchFailure`) — tag ``json:"fail_subscriptions"``: FailSubscriptions lists any failed subscription entries returned inline.
- `SuccessSubscriptions` (`[]SubscriptionBatchSuccess`) — tag ``json:"success_subscriptions"``: SuccessSubscriptions lists any succeeded subscription entries returned inline.

#### `type SubscriptionSubscriber` (struct)

```go
type SubscriptionSubscriber struct {
	// Code is the unique subscriber code.
	Code string `json:"code"`
	// Name is the subscriber's full name.
	Name string `json:"name"`
	// Email is the subscriber's email address.
	Email string `json:"email"`
	// UCode is the subscriber's unique Hotmart user identifier.
	UCode string `json:"ucode"`
}
```

SubscriptionSubscriber identifies a subscriber inside subscription payloads.

**Campos:**

- `Code` (`string`) — tag ``json:"code"``: Code is the unique subscriber code.
- `Name` (`string`) — tag ``json:"name"``: Name is the subscriber's full name.
- `Email` (`string`) — tag ``json:"email"``: Email is the subscriber's email address.
- `UCode` (`string`) — tag ``json:"ucode"``: UCode is the subscriber's unique Hotmart user identifier.

#### `type SubscriptionSummaryItem` (struct)

```go
type SubscriptionSummaryItem struct {
	// SubscriberCode is the unique subscriber code.
	SubscriberCode string `json:"subscriber_code"`
	// SubscriptionID is the numeric subscription ID.
	SubscriptionID int64 `json:"subscription_id"`
	// Status is the subscription status.
	Status SubscriptionStatus `json:"status"`
	// AccessionDate is when the subscription started (Unix ms).
	AccessionDate EpochMillis `json:"accession_date"`
	// DateNextCharge is the next scheduled charge date (Unix ms).
	DateNextCharge EpochMillis `json:"date_next_charge"`
	// Lifetime is the subscription lifetime in days.
	Lifetime int `json:"lifetime"`
	// PlanName is the subscribed plan name.
	PlanName string `json:"plan_name"`
	// ProductName is the subscribed product name.
	ProductName string `json:"product_name"`
	// ProductID is the numeric product ID.
	ProductID int64 `json:"product_id"`
	// Subscriber holds subscriber identity details.
	Subscriber SubscriptionSubscriber `json:"subscriber"`
	// LastRecurrency summarizes the latest recurrence cycle.
	LastRecurrency SubscriptionRecurrency `json:"last_recurrency"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

SubscriptionSummaryItem represents an entry returned by
[SubscriptionsService.Summary].

**Campos:**

- `SubscriberCode` (`string`) — tag ``json:"subscriber_code"``: SubscriberCode is the unique subscriber code.
- `SubscriptionID` (`int64`) — tag ``json:"subscription_id"``: SubscriptionID is the numeric subscription ID.
- `Status` (`SubscriptionStatus`) — tag ``json:"status"``: Status is the subscription status.
- `AccessionDate` (`EpochMillis`) — tag ``json:"accession_date"``: AccessionDate is when the subscription started (Unix ms).
- `DateNextCharge` (`EpochMillis`) — tag ``json:"date_next_charge"``: DateNextCharge is the next scheduled charge date (Unix ms).
- `Lifetime` (`int`) — tag ``json:"lifetime"``: Lifetime is the subscription lifetime in days.
- `PlanName` (`string`) — tag ``json:"plan_name"``: PlanName is the subscribed plan name.
- `ProductName` (`string`) — tag ``json:"product_name"``: ProductName is the subscribed product name.
- `ProductID` (`int64`) — tag ``json:"product_id"``: ProductID is the numeric product ID.
- `Subscriber` (`SubscriptionSubscriber`) — tag ``json:"subscriber"``: Subscriber holds subscriber identity details.
- `LastRecurrency` (`SubscriptionRecurrency`) — tag ``json:"last_recurrency"``: LastRecurrency summarizes the latest recurrence cycle.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (s SubscriptionSummaryItem) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [SubscriptionSummaryItem] fields merged with unknown fields preserved in Extra.

```go
func (s *SubscriptionSummaryItem) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [SubscriptionSummaryItem] fields and preserves unknown JSON keys in Extra.

#### `type SubscriptionTransactionItem` (struct)

```go
type SubscriptionTransactionItem struct {
	// Transaction is the Hotmart transaction code.
	Transaction string `json:"transaction"`
	// SubscriberCode is the subscriber code.
	SubscriberCode string `json:"subscriber_code"`
	// Status is the transaction status.
	Status TransactionStatus `json:"status"`
	// RecurrencyStatus is the recurrence status.
	RecurrencyStatus string `json:"recurrency_status"`
	// BillingType is the billing type.
	BillingType string `json:"billing_type"`
	// PaymentType is the payment type.
	PaymentType PaymentType `json:"payment_type"`
	// OrderDate is when the order was created (Unix ms).
	OrderDate EpochMillis `json:"order_date"`
	// ApprovedDate is when the payment was approved (Unix ms).
	ApprovedDate EpochMillis `json:"approved_date"`
	// Product identifies the subscribed product.
	Product SaleProductRef `json:"product"`
	// Plan describes the subscribed plan.
	Plan SubscriptionPlan `json:"plan"`
	// Price is the transaction amount.
	Price Money `json:"price"`
	// Buyer holds buyer details.
	Buyer SaleBuyer `json:"buyer"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

SubscriptionTransactionItem represents a billing transaction for a
subscription.

**Campos:**

- `Transaction` (`string`) — tag ``json:"transaction"``: Transaction is the Hotmart transaction code.
- `SubscriberCode` (`string`) — tag ``json:"subscriber_code"``: SubscriberCode is the subscriber code.
- `Status` (`TransactionStatus`) — tag ``json:"status"``: Status is the transaction status.
- `RecurrencyStatus` (`string`) — tag ``json:"recurrency_status"``: RecurrencyStatus is the recurrence status.
- `BillingType` (`string`) — tag ``json:"billing_type"``: BillingType is the billing type.
- `PaymentType` (`PaymentType`) — tag ``json:"payment_type"``: PaymentType is the payment type.
- `OrderDate` (`EpochMillis`) — tag ``json:"order_date"``: OrderDate is when the order was created (Unix ms).
- `ApprovedDate` (`EpochMillis`) — tag ``json:"approved_date"``: ApprovedDate is when the payment was approved (Unix ms).
- `Product` (`SaleProductRef`) — tag ``json:"product"``: Product identifies the subscribed product.
- `Plan` (`SubscriptionPlan`) — tag ``json:"plan"``: Plan describes the subscribed plan.
- `Price` (`Money`) — tag ``json:"price"``: Price is the transaction amount.
- `Buyer` (`SaleBuyer`) — tag ``json:"buyer"``: Buyer holds buyer details.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (s SubscriptionTransactionItem) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [SubscriptionTransactionItem] fields merged with unknown fields preserved in Extra.

```go
func (s *SubscriptionTransactionItem) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [SubscriptionTransactionItem] fields and preserves unknown JSON keys in Extra.

#### `type SubscriptionTransactionsOptions` (struct)

```go
type SubscriptionTransactionsOptions struct {
	// ListOptions configures max_results, page_token, and select.
	ListOptions
	// ProductID filters by numeric product ID.
	ProductID int64
	// SubscriberCode filters by subscriber code.
	SubscriberCode string
	// TransactionDate filters transactions from this UTC timestamp (Unix ms).
	TransactionDate EpochMillis
	// EndTransactionDate filters transactions up to this UTC timestamp (Unix ms).
	EndTransactionDate EpochMillis
	// TransactionStatus filters by transaction status.
	TransactionStatus TransactionStatus
	// BillingType filters by billing type.
	BillingType string
	// RecurrencyStatus filters by recurrence status.
	RecurrencyStatus string
	// PurchasePaymentType filters by purchase payment type.
	PurchasePaymentType PaymentType
	// OfferCode filters by offer code.
	OfferCode string
}
```

SubscriptionTransactionsOptions configures filters for
[SubscriptionsService.Transactions].

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions configures max_results, page_token, and select.
- `ProductID` (`int64`): ProductID filters by numeric product ID.
- `SubscriberCode` (`string`): SubscriberCode filters by subscriber code.
- `TransactionDate` (`EpochMillis`): TransactionDate filters transactions from this UTC timestamp (Unix ms).
- `EndTransactionDate` (`EpochMillis`): EndTransactionDate filters transactions up to this UTC timestamp (Unix ms).
- `TransactionStatus` (`TransactionStatus`): TransactionStatus filters by transaction status.
- `BillingType` (`string`): BillingType filters by billing type.
- `RecurrencyStatus` (`string`): RecurrencyStatus filters by recurrence status.
- `PurchasePaymentType` (`PaymentType`): PurchasePaymentType filters by purchase payment type.
- `OfferCode` (`string`): OfferCode filters by offer code.

#### `type SubscriptionsListOptions` (struct)

```go
type SubscriptionsListOptions struct {
	// ListOptions configures max_results, page_token, and select.
	ListOptions
	// ProductID filters by numeric product ID.
	ProductID int64
	// Plan filters by plan name.
	Plan string
	// PlanID filters by numeric plan ID.
	PlanID int64
	// AccessionDate filters subscriptions starting from this UTC timestamp (Unix ms).
	AccessionDate EpochMillis
	// EndAccessionDate filters subscriptions up to this UTC timestamp (Unix ms).
	EndAccessionDate EpochMillis
	// Status filters by subscription status.
	Status SubscriptionStatus
	// SubscriberCode filters by subscriber code.
	SubscriberCode string
	// SubscriberEmail filters by subscriber email.
	SubscriberEmail string
	// Transaction filters by transaction code.
	Transaction string
	// Trial filters by trial status when non-nil.
	Trial *bool
	// CancelationDate filters cancellations from this UTC timestamp (Unix ms).
	CancelationDate EpochMillis
	// EndCancelationDate filters cancellations up to this UTC timestamp (Unix ms).
	EndCancelationDate EpochMillis
	// DateNextCharge filters next charge from this UTC timestamp (Unix ms).
	DateNextCharge EpochMillis
	// EndDateNextCharge filters next charge up to this UTC timestamp (Unix ms).
	EndDateNextCharge EpochMillis
}
```

SubscriptionsListOptions configures filters for [SubscriptionsService.List]
and [SubscriptionsService.All].

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions configures max_results, page_token, and select.
- `ProductID` (`int64`): ProductID filters by numeric product ID.
- `Plan` (`string`): Plan filters by plan name.
- `PlanID` (`int64`): PlanID filters by numeric plan ID.
- `AccessionDate` (`EpochMillis`): AccessionDate filters subscriptions starting from this UTC timestamp (Unix ms).
- `EndAccessionDate` (`EpochMillis`): EndAccessionDate filters subscriptions up to this UTC timestamp (Unix ms).
- `Status` (`SubscriptionStatus`): Status filters by subscription status.
- `SubscriberCode` (`string`): SubscriberCode filters by subscriber code.
- `SubscriberEmail` (`string`): SubscriberEmail filters by subscriber email.
- `Transaction` (`string`): Transaction filters by transaction code.
- `Trial` (`*bool`): Trial filters by trial status when non-nil.
- `CancelationDate` (`EpochMillis`): CancelationDate filters cancellations from this UTC timestamp (Unix ms).
- `EndCancelationDate` (`EpochMillis`): EndCancelationDate filters cancellations up to this UTC timestamp (Unix ms).
- `DateNextCharge` (`EpochMillis`): DateNextCharge filters next charge from this UTC timestamp (Unix ms).
- `EndDateNextCharge` (`EpochMillis`): EndDateNextCharge filters next charge up to this UTC timestamp (Unix ms).

#### `type SubscriptionsService` (struct)

```go
type SubscriptionsService struct {
	// client is the parent Hotmart API client.
	client *Client
}
```

SubscriptionsService provides operations on Hotmart subscriptions, billing
cycles, cancellations, reactivations, due days, and plan switches.

**Métodos:**

```go
func (s *SubscriptionsService) All(ctx context.Context, opts SubscriptionsListOptions) iter.Seq2[SubscriptionItem, error]
```

- **Parâmetros:** `ctx context.Context`, `opts SubscriptionsListOptions`
- **Retornos:** `iter.Seq2[SubscriptionItem, error]`

All iterates over all pages of subscriptions.

```go
func (s *SubscriptionsService) Cancel(ctx context.Context, subscriberCode string, req CancelSubscriptionRequest) (SubscriptionStatusResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `subscriberCode string`, `req CancelSubscriptionRequest`
- **Retornos:** `SubscriptionStatusResponse`, `*Response`, `error`

Cancel cancels a single subscription via
POST /payments/api/v1/subscriptions/{subscriber_code}/cancel.

WARNING: This operation affects billing and may notify the subscriber by
email. It never retries automatically and never follows HTTP redirects.

```go
func (s *SubscriptionsService) CancelBatch(ctx context.Context, req CancelSubscriptionsBatchRequest) (SubscriptionBatchResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `req CancelSubscriptionsBatchRequest`
- **Retornos:** `SubscriptionBatchResponse`, `*Response`, `error`

CancelBatch cancels multiple subscriptions via
POST /payments/api/v1/subscriptions/cancel, returning per-item successes and
failures.

WARNING: This operation affects billing and may notify subscribers by email.
It never retries automatically and never follows HTTP redirects.

```go
func (s *SubscriptionsService) ChangeDueDay(ctx context.Context, subscriberCode string, req ChangeDueDayRequest) (ChangeDueDayResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `subscriberCode string`, `req ChangeDueDayRequest`
- **Retornos:** `ChangeDueDayResponse`, `*Response`, `error`

ChangeDueDay updates the billing due day of a subscription via
PATCH /payments/api/v1/subscriptions/{subscriber_code}.

WARNING: This operation alters recurring billing schedules. It never retries
automatically and never follows HTTP redirects.

```go
func (s *SubscriptionsService) List(ctx context.Context, opts SubscriptionsListOptions) (Page[SubscriptionItem], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts SubscriptionsListOptions`
- **Retornos:** `Page[SubscriptionItem]`, `*Response`, `error`

List retrieves a page of subscriptions via GET /payments/api/v1/subscriptions.

```go
func (s *SubscriptionsService) ListSwitchPlans(ctx context.Context, opts SwitchPlanListOptions) (SwitchPlanListResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts SwitchPlanListOptions`
- **Retornos:** `SwitchPlanListResponse`, `*Response`, `error`

ListSwitchPlans lists eligible destination plans for a subscriber via
GET /payments/api/v1/subscriptions/switch-plan/plans.

```go
func (s *SubscriptionsService) Purchases(ctx context.Context, subscriberCode string) ([]SubscriptionPurchase, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `subscriberCode string`
- **Retornos:** `[]SubscriptionPurchase`, `*Response`, `error`

Purchases retrieves all purchases for subscriberCode via
GET /payments/api/v1/subscriptions/{subscriber_code}/purchases.

```go
func (s *SubscriptionsService) Reactivate(ctx context.Context, subscriberCode string, req ReactivateSubscriptionRequest) (SubscriptionStatusResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `subscriberCode string`, `req ReactivateSubscriptionRequest`
- **Retornos:** `SubscriptionStatusResponse`, `*Response`, `error`

Reactivate requests reactivation of a subscription via
POST /payments/api/v1/subscriptions/{subscriber_code}/reactivate.

WARNING: This operation may charge the subscriber immediately and sends an
email with a payment link. Callers must explicitly set [ReactivateSubscriptionRequest.Charge]
to true or false (nil is rejected). It never retries automatically and never
follows HTTP redirects.

```go
func (s *SubscriptionsService) ReactivateBatch(ctx context.Context, req ReactivateSubscriptionsBatchRequest) (SubscriptionBatchResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `req ReactivateSubscriptionsBatchRequest`
- **Retornos:** `SubscriptionBatchResponse`, `*Response`, `error`

ReactivateBatch requests reactivation of multiple subscriptions via
POST /payments/api/v1/subscriptions/reactivate, returning per-item successes
and failures.

WARNING: This operation may charge subscribers immediately and sends emails.
Callers must explicitly set [ReactivateSubscriptionsBatchRequest.Charge] to
true or false (nil is rejected). It never retries automatically and never
follows HTTP redirects.

```go
func (s *SubscriptionsService) Summary(ctx context.Context, opts SubscriptionsSummaryOptions) (Page[SubscriptionSummaryItem], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts SubscriptionsSummaryOptions`
- **Retornos:** `Page[SubscriptionSummaryItem]`, `*Response`, `error`

Summary retrieves a page of subscription summaries via
GET /payments/api/v1/subscriptions/summary.

```go
func (s *SubscriptionsService) SwitchPlan(ctx context.Context, req SwitchPlanRequest) (SwitchPlanResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `req SwitchPlanRequest`
- **Retornos:** `SwitchPlanResponse`, `*Response`, `error`

SwitchPlan switches a subscriber to a different plan via
POST /payments/api/v1/subscriptions/switch-plan.

WARNING: This operation modifies recurring billing and pricing for the
subscriber. It never retries automatically and never follows HTTP redirects.

```go
func (s *SubscriptionsService) Transactions(ctx context.Context, opts SubscriptionTransactionsOptions) (Page[SubscriptionTransactionItem], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts SubscriptionTransactionsOptions`
- **Retornos:** `Page[SubscriptionTransactionItem]`, `*Response`, `error`

Transactions retrieves subscription billing transactions via
GET /payments/api/v1/subscriptions/transactions.

#### `type SubscriptionsSummaryOptions` (struct)

```go
type SubscriptionsSummaryOptions struct {
	// ListOptions configures max_results, page_token, and select.
	ListOptions
	// ProductID filters by numeric product ID.
	ProductID int64
	// SubscriberCode filters by subscriber code.
	SubscriberCode string
	// AccessionDate filters by start of accession date range (Unix ms).
	AccessionDate EpochMillis
	// EndAccessionDate filters by end of accession date range (Unix ms).
	EndAccessionDate EpochMillis
	// DateNextCharge filters by start of next charge date range (Unix ms).
	DateNextCharge EpochMillis
	// EndDateNextCharge filters by end of next charge date range (Unix ms).
	EndDateNextCharge EpochMillis
}
```

SubscriptionsSummaryOptions configures filters for
[SubscriptionsService.Summary].

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions configures max_results, page_token, and select.
- `ProductID` (`int64`): ProductID filters by numeric product ID.
- `SubscriberCode` (`string`): SubscriberCode filters by subscriber code.
- `AccessionDate` (`EpochMillis`): AccessionDate filters by start of accession date range (Unix ms).
- `EndAccessionDate` (`EpochMillis`): EndAccessionDate filters by end of accession date range (Unix ms).
- `DateNextCharge` (`EpochMillis`): DateNextCharge filters by start of next charge date range (Unix ms).
- `EndDateNextCharge` (`EpochMillis`): EndDateNextCharge filters by end of next charge date range (Unix ms).

#### `type SwitchPlanListOptions` (struct)

```go
type SwitchPlanListOptions struct {
	// ProductID is the required numeric product ID.
	ProductID int64
	// SubscriberCode is the required subscriber code.
	SubscriberCode string
	// Select is an optional comma-separated field list for Custom Response.
	Select string
}
```

SwitchPlanListOptions configures [SubscriptionsService.ListSwitchPlans].

**Campos:**

- `ProductID` (`int64`): ProductID is the required numeric product ID.
- `SubscriberCode` (`string`): SubscriberCode is the required subscriber code.
- `Select` (`string`): Select is an optional comma-separated field list for Custom Response.

#### `type SwitchPlanListResponse` (struct)

```go
type SwitchPlanListResponse struct {
	// Plans lists the eligible destination plans.
	Plans []SwitchPlanOption `json:"plans"`
}
```

SwitchPlanListResponse wraps the eligible plans returned by
[SubscriptionsService.ListSwitchPlans].

**Campos:**

- `Plans` (`[]SwitchPlanOption`) — tag ``json:"plans"``: Plans lists the eligible destination plans.

#### `type SwitchPlanOption` (struct)

```go
type SwitchPlanOption struct {
	// Name is the plan name.
	Name string `json:"name"`
	// OfferKey is the offer key required to switch to this plan.
	OfferKey string `json:"offer_key"`
	// RecurrencyPeriod is the billing period in days.
	RecurrencyPeriod int `json:"recurrency_period"`
	// Price is the plan price.
	Price Money `json:"price"`
}
```

SwitchPlanOption represents an eligible plan returned by
[SubscriptionsService.ListSwitchPlans].

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the plan name.
- `OfferKey` (`string`) — tag ``json:"offer_key"``: OfferKey is the offer key required to switch to this plan.
- `RecurrencyPeriod` (`int`) — tag ``json:"recurrency_period"``: RecurrencyPeriod is the billing period in days.
- `Price` (`Money`) — tag ``json:"price"``: Price is the plan price.

#### `type SwitchPlanRequest` (struct)

```go
type SwitchPlanRequest struct {
	// SubscriberCode is the subscriber code to switch.
	SubscriberCode string `json:"subscriber_code"`
	// OfferKey is the target plan offer key.
	OfferKey string `json:"offer_key"`
}
```

SwitchPlanRequest configures [SubscriptionsService.SwitchPlan].

**Campos:**

- `SubscriberCode` (`string`) — tag ``json:"subscriber_code"``: SubscriberCode is the subscriber code to switch.
- `OfferKey` (`string`) — tag ``json:"offer_key"``: OfferKey is the target plan offer key.

#### `type SwitchPlanResponse` (struct)

```go
type SwitchPlanResponse struct {
	// SubscriberCode is the subscriber code.
	SubscriberCode string `json:"subscriber_code"`
	// OfferKey is the new offer key.
	OfferKey string `json:"offer_key"`
	// Status is the updated subscription status.
	Status SubscriptionStatus `json:"status"`
}
```

SwitchPlanResponse represents the result of [SubscriptionsService.SwitchPlan].

**Campos:**

- `SubscriberCode` (`string`) — tag ``json:"subscriber_code"``: SubscriberCode is the subscriber code.
- `OfferKey` (`string`) — tag ``json:"offer_key"``: OfferKey is the new offer key.
- `Status` (`SubscriptionStatus`) — tag ``json:"status"``: Status is the updated subscription status.

#### `type TicketsService` (struct)

```go
type TicketsService struct {
	// client is the parent Hotmart API client.
	client *Client
}
```

TicketsService provides operations on Hotmart events and event tickets.

**Métodos:**

```go
func (s *TicketsService) AllParticipants(ctx context.Context, eventID int64, opts EventParticipantsOptions) iter.Seq2[EventParticipant, error]
```

- **Parâmetros:** `ctx context.Context`, `eventID int64`, `opts EventParticipantsOptions`
- **Retornos:** `iter.Seq2[EventParticipant, error]`

AllParticipants iterates over all pages of participants for eventID.

```go
func (s *TicketsService) EventInfo(ctx context.Context, eventID int64) (EventInfo, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `eventID int64`
- **Retornos:** `EventInfo`, `*Response`, `error`

EventInfo retrieves metadata for eventID via
GET /events/api/v1/{event_id}/info.

```go
func (s *TicketsService) Participants(ctx context.Context, eventID int64, opts EventParticipantsOptions) (Page[EventParticipant], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `eventID int64`, `opts EventParticipantsOptions`
- **Retornos:** `Page[EventParticipant]`, `*Response`, `error`

Participants retrieves a page of event participants via
GET /events/api/v1/{event_id}/participants.

#### `type Token` (struct)

```go
type Token struct {
	// AccessToken is the bearer token value wrapped in [Secret].
	AccessToken Secret `json:"access_token,omitzero"`
	// Expiry is the instant after which the token should no longer be used. A
	// zero value indicates the token has no known expiration.
	Expiry time.Time `json:"expiry,omitzero"`
}
```

Token represents an OAuth 2.0 access token and its expiration timestamp.

**Campos:**

- `AccessToken` (`Secret`) — tag ``json:"access_token,omitzero"``: AccessToken is the bearer token value wrapped in [Secret].
- `Expiry` (`time.Time`) — tag ``json:"expiry,omitzero"``: Expiry is the instant after which the token should no longer be used. A

#### `type TokenChargeResponse` (struct)

```go
type TokenChargeResponse struct {
	// Transaction is the resulting Hotmart transaction code.
	Transaction string `json:"transaction"`
	// Status is the transaction status.
	Status TransactionStatus `json:"status"`
	// Price is the charged monetary amount.
	Price Money `json:"price"`
}
```

TokenChargeResponse represents the result of a token-based charge.

**Campos:**

- `Transaction` (`string`) — tag ``json:"transaction"``: Transaction is the resulting Hotmart transaction code.
- `Status` (`TransactionStatus`) — tag ``json:"status"``: Status is the transaction status.
- `Price` (`Money`) — tag ``json:"price"``: Price is the charged monetary amount.

#### `type TokenSource` (interface)

```go
type TokenSource interface {
	// Token returns a valid [Token], refreshing it if necessary.
	Token(ctx context.Context) (Token, error)
}
```

TokenSource supplies OAuth 2.0 access tokens. Implementations shared with a
[Client] must be safe for concurrent use.

**Métodos da interface:**

- `Token` (`func(ctx context.Context) (Token, error)`): Token returns a valid [Token], refreshing it if necessary.

**Construtores:**

```go
func ClientCredentials(cfg ClientCredentialsConfig) (TokenSource, error)
```

- **Parâmetros:** `cfg ClientCredentialsConfig`
- **Retornos:** `TokenSource`, `error`

ClientCredentials returns a concurrent-safe [TokenSource] that fetches and
caches OAuth 2.0 tokens using Hotmart's client_credentials format (Basic
Authorization header plus grant_type, client_id, and client_secret in the
request query string). Only one refresh runs at a time; concurrent callers
wait while respecting their own contexts, and canceling one caller does not
abort the refresh for others. Secrets never appear in errors, logs, or
redirects.

#### `type TransactionStatus` (named)

```go
type TransactionStatus string
```

TransactionStatus represents the status of a Hotmart sale or transaction.
Unknown values returned by the API are preserved as-is.

#### `type UserAddress` (struct)

```go
type UserAddress struct {
	// City is the city name.
	City string `json:"city"`
	// State is the state or province code.
	State string `json:"state"`
	// Country is the country name or code.
	Country string `json:"country"`
	// ZipCode is the postal code.
	ZipCode string `json:"zip_code"`
	// Address is the street address.
	Address string `json:"address"`
	// Number is the street number.
	Number string `json:"number"`
	// Complement is the address complement.
	Complement string `json:"complement"`
	// Neighborhood is the neighborhood or district.
	Neighborhood string `json:"neighborhood"`
}
```

UserAddress represents a postal address returned in sales participant data.

**Campos:**

- `City` (`string`) — tag ``json:"city"``: City is the city name.
- `State` (`string`) — tag ``json:"state"``: State is the state or province code.
- `Country` (`string`) — tag ``json:"country"``: Country is the country name or code.
- `ZipCode` (`string`) — tag ``json:"zip_code"``: ZipCode is the postal code.
- `Address` (`string`) — tag ``json:"address"``: Address is the street address.
- `Number` (`string`) — tag ``json:"number"``: Number is the street number.
- `Complement` (`string`) — tag ``json:"complement"``: Complement is the address complement.
- `Neighborhood` (`string`) — tag ``json:"neighborhood"``: Neighborhood is the neighborhood or district.

#### `type UserDocument` (struct)

```go
type UserDocument struct {
	// Value is the document number.
	Value string `json:"value"`
	// Type is the document type.
	Type string `json:"type"`
}
```

UserDocument represents an identification document (such as CPF or CNPJ).

**Campos:**

- `Value` (`string`) — tag ``json:"value"``: Value is the document number.
- `Type` (`string`) — tag ``json:"type"``: Type is the document type.

#### `type UserProfile` (struct)

```go
type UserProfile struct {
	// ID is the numeric user ID.
	ID int64 `json:"id"`
	// UCode is the unique Hotmart user identifier.
	UCode string `json:"ucode"`
	// Name is the user's full name.
	Name string `json:"name"`
	// Email is the user's email address.
	Email string `json:"email"`
	// Locale is the user's locale.
	Locale string `json:"locale"`
	// Timezone is the user's timezone identifier.
	Timezone string `json:"timezone"`
	// PictureURL is the profile avatar URL, if available.
	PictureURL string `json:"picture_url"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

UserProfile represents the authenticated Hotmart user returned by
[UserService.Me].

**Campos:**

- `ID` (`int64`) — tag ``json:"id"``: ID is the numeric user ID.
- `UCode` (`string`) — tag ``json:"ucode"``: UCode is the unique Hotmart user identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the user's full name.
- `Email` (`string`) — tag ``json:"email"``: Email is the user's email address.
- `Locale` (`string`) — tag ``json:"locale"``: Locale is the user's locale.
- `Timezone` (`string`) — tag ``json:"timezone"``: Timezone is the user's timezone identifier.
- `PictureURL` (`string`) — tag ``json:"picture_url"``: PictureURL is the profile avatar URL, if available.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (u UserProfile) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [UserProfile] fields merged with unknown fields preserved in Extra.

```go
func (u *UserProfile) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [UserProfile] fields and preserves unknown JSON keys in Extra.

#### `type UserService` (struct)

```go
type UserService struct {
	// client is the parent Hotmart API client.
	client *Client
}
```

UserService provides operations on the authenticated Hotmart user profile.

**Métodos:**

```go
func (s *UserService) Me(ctx context.Context) (UserProfile, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `UserProfile`, `*Response`, `error`

Me retrieves the authenticated user's profile via GET /user/api/v1/me.

#### `type WebhookBuyer` (struct)

```go
type WebhookBuyer struct {
	// Email is the buyer's email address.
	Email string `json:"email"`
	// Name is the buyer's full name.
	Name string `json:"name"`
	// Document is the buyer's document number, if present.
	Document string `json:"document,omitempty"`
	// CheckoutPhone is the buyer's phone number, if present.
	CheckoutPhone string `json:"checkout_phone,omitempty"`
}
```

WebhookBuyer identifies the buyer in a webhook payload.

**Campos:**

- `Email` (`string`) — tag ``json:"email"``: Email is the buyer's email address.
- `Name` (`string`) — tag ``json:"name"``: Name is the buyer's full name.
- `Document` (`string`) — tag ``json:"document,omitempty"``: Document is the buyer's document number, if present.
- `CheckoutPhone` (`string`) — tag ``json:"checkout_phone,omitempty"``: CheckoutPhone is the buyer's phone number, if present.

#### `type WebhookCartAbandonmentData` (struct)

```go
type WebhookCartAbandonmentData struct {
	// Affiliate holds optional affiliate info as raw JSON because the official
	// cart abandonment webhook docs do not specify a fixed schema for all
	// affiliate fields:
	// https://developers.hotmart.com/docs/pt-BR/2.0.0/webhook/cart-abandonment-webhook/
	Affiliate json.RawMessage `json:"affiliate,omitempty"`
	// Product identifies the product left in the cart.
	Product WebhookProduct `json:"product"`
	// Buyer holds buyer details captured before abandonment.
	Buyer WebhookBuyer `json:"buyer"`
	// Offer identifies the checkout offer.
	Offer SaleOffer `json:"offer"`
}
```

WebhookCartAbandonmentData is the typed payload for [EventCartAbandonment].

**Campos:**

- `Affiliate` (`json.RawMessage`) — tag ``json:"affiliate,omitempty"``: Affiliate holds optional affiliate info as raw JSON because the official
- `Product` (`WebhookProduct`) — tag ``json:"product"``: Product identifies the product left in the cart.
- `Buyer` (`WebhookBuyer`) — tag ``json:"buyer"``: Buyer holds buyer details captured before abandonment.
- `Offer` (`SaleOffer`) — tag ``json:"offer"``: Offer identifies the checkout offer.

#### `type WebhookClubFirstAccessData` (struct)

```go
type WebhookClubFirstAccessData struct {
	// Product identifies the Club product.
	Product WebhookProduct `json:"product"`
	// User identifies the student.
	User WebhookBuyer `json:"user"`
}
```

WebhookClubFirstAccessData is the typed payload for [EventClubFirstAccess].

**Campos:**

- `Product` (`WebhookProduct`) — tag ``json:"product"``: Product identifies the Club product.
- `User` (`WebhookBuyer`) — tag ``json:"user"``: User identifies the student.

#### `type WebhookClubModuleCompletedData` (struct)

```go
type WebhookClubModuleCompletedData struct {
	// Product identifies the Club product.
	Product WebhookProduct `json:"product"`
	// User identifies the student.
	User WebhookBuyer `json:"user"`
	// Module identifies the completed module.
	Module ClubModule `json:"module"`
}
```

WebhookClubModuleCompletedData is the typed payload for
[EventClubModuleCompleted].

**Campos:**

- `Product` (`WebhookProduct`) — tag ``json:"product"``: Product identifies the Club product.
- `User` (`WebhookBuyer`) — tag ``json:"user"``: User identifies the student.
- `Module` (`ClubModule`) — tag ``json:"module"``: Module identifies the completed module.

#### `type WebhookEvent` (struct)

```go
type WebhookEvent struct {
	// ID is the unique UUID v4 event delivery identifier for deduplication.
	ID string `json:"id"`
	// CreationDate is when Hotmart created the event (Unix ms).
	CreationDate EpochMillis `json:"creation_date"`
	// Event is the Hotmart Webhook v2.0.0 event type.
	Event WebhookEventType `json:"event"`
	// Version is the webhook schema version (for example, "2.0.0").
	Version string `json:"version"`
	// Data holds the raw JSON payload for the event, preserved for both known
	// and unknown event types.
	Data json.RawMessage `json:"data"`
}
```

WebhookEvent represents a verified Hotmart Webhook v2.0.0 envelope.

IMPORTANT: Hotmart does NOT cryptographically sign the webhook body (there
is no HMAC over the payload). Verification validates only the shared Hottok
header (X-HOTMART-HOTTOK) in constant time. Consumers should deduplicate
deliveries using [WebhookEvent.ID] (UUID v4).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the unique UUID v4 event delivery identifier for deduplication.
- `CreationDate` (`EpochMillis`) — tag ``json:"creation_date"``: CreationDate is when Hotmart created the event (Unix ms).
- `Event` (`WebhookEventType`) — tag ``json:"event"``: Event is the Hotmart Webhook v2.0.0 event type.
- `Version` (`string`) — tag ``json:"version"``: Version is the webhook schema version (for example, "2.0.0").
- `Data` (`json.RawMessage`) — tag ``json:"data"``: Data holds the raw JSON payload for the event, preserved for both known

**Construtores:**

```go
func ParseWebhook(payload []byte, header http.Header, hottok Secret, opts ...WebhookOption) (WebhookEvent, error)
```

- **Parâmetros:** `payload []byte`, `header http.Header`, `hottok Secret`, `opts ...WebhookOption`
- **Retornos:** `WebhookEvent`, `error`

ParseWebhook verifies the X-HOTMART-HOTTOK header with [VerifyWebhook],
enforces the payload size limit, and decodes payload into a [WebhookEvent].

```go
func ParseWebhookRequest(r *http.Request, hottok Secret, opts ...WebhookOption) (WebhookEvent, error)
```

- **Parâmetros:** `r *http.Request`, `hottok Secret`, `opts ...WebhookOption`
- **Retornos:** `WebhookEvent`, `error`

ParseWebhookRequest verifies X-HOTMART-HOTTOK on r, reads at most maxBytes
from r.Body, and decodes the payload into a [WebhookEvent].

**Métodos:**

```go
func (e WebhookEvent) CartAbandonmentData() (WebhookCartAbandonmentData, error)
```

- **Retornos:** `WebhookCartAbandonmentData`, `error`

CartAbandonmentData decodes [WebhookEvent.Data] into
[WebhookCartAbandonmentData].

```go
func (e WebhookEvent) ClubFirstAccessData() (WebhookClubFirstAccessData, error)
```

- **Retornos:** `WebhookClubFirstAccessData`, `error`

ClubFirstAccessData decodes [WebhookEvent.Data] into
[WebhookClubFirstAccessData].

```go
func (e WebhookEvent) ClubModuleCompletedData() (WebhookClubModuleCompletedData, error)
```

- **Retornos:** `WebhookClubModuleCompletedData`, `error`

ClubModuleCompletedData decodes [WebhookEvent.Data] into
[WebhookClubModuleCompletedData].

```go
func (e WebhookEvent) OrderFulfillmentData() (WebhookOrderFulfillmentData, error)
```

- **Retornos:** `WebhookOrderFulfillmentData`, `error`

OrderFulfillmentData decodes [WebhookEvent.Data] into
[WebhookOrderFulfillmentData].

```go
func (e WebhookEvent) PurchaseData() (WebhookPurchaseData, error)
```

- **Retornos:** `WebhookPurchaseData`, `error`

PurchaseData decodes [WebhookEvent.Data] into [WebhookPurchaseData].

```go
func (e WebhookEvent) SubscriptionCancellationData() (WebhookSubscriptionCancellationData, error)
```

- **Retornos:** `WebhookSubscriptionCancellationData`, `error`

SubscriptionCancellationData decodes [WebhookEvent.Data] into
[WebhookSubscriptionCancellationData].

```go
func (e WebhookEvent) SwitchPlanData() (WebhookSwitchPlanData, error)
```

- **Retornos:** `WebhookSwitchPlanData`, `error`

SwitchPlanData decodes [WebhookEvent.Data] into [WebhookSwitchPlanData].

```go
func (e WebhookEvent) UpdateChargeDateData() (WebhookUpdateChargeDateData, error)
```

- **Retornos:** `WebhookUpdateChargeDateData`, `error`

UpdateChargeDateData decodes [WebhookEvent.Data] into
[WebhookUpdateChargeDateData].

#### `type WebhookEventType` (named)

```go
type WebhookEventType string
```

WebhookEventType identifies a Hotmart Webhook v2.0.0 event. Unknown event
names are preserved as-is so new events never break decoding.

#### `type WebhookMoney` (struct)

```go
type WebhookMoney struct {
	// Value is the exact decimal amount (never float64).
	Value Decimal `json:"value"`
	// CurrencyValue is the ISO 4217 currency code.
	CurrencyValue string `json:"currency_value"`
}
```

WebhookMoney represents a monetary amount in Hotmart Webhook v2.0.0 payloads,
where the currency field is named "currency_value" (unlike REST's
"currency_code").

**Campos:**

- `Value` (`Decimal`) — tag ``json:"value"``: Value is the exact decimal amount (never float64).
- `CurrencyValue` (`string`) — tag ``json:"currency_value"``: CurrencyValue is the ISO 4217 currency code.

#### `type WebhookOption` (named)

```go
type WebhookOption func(*webhookConfig)
```

WebhookOption configures [VerifyWebhook], [ParseWebhook], and
[ParseWebhookRequest].

**Construtores:**

```go
func WithWebhookHeader(name string) WebhookOption
```

- **Parâmetros:** `name string`
- **Retornos:** `WebhookOption`

WithWebhookHeader overrides the HTTP header name inspected for the Hottok
token (default [DefaultWebhookHeader], "X-HOTMART-HOTTOK").

```go
func WithWebhookMaxBytes(n int64) WebhookOption
```

- **Parâmetros:** `n int64`
- **Retornos:** `WebhookOption`

WithWebhookMaxBytes overrides the maximum accepted webhook body size
(default [DefaultMaxWebhookBytes], 1 MiB). Non-positive values are ignored.

#### `type WebhookOrderFulfillmentData` (struct)

```go
type WebhookOrderFulfillmentData struct {
	// Transaction is the Hotmart transaction code.
	Transaction string `json:"transaction"`
	// Product identifies the physical product.
	Product WebhookProduct `json:"product"`
	// Buyer holds buyer details.
	Buyer WebhookBuyer `json:"buyer"`
	// Price holds the order monetary amount.
	Price WebhookMoney `json:"price"`
	// Shipping preserves logistics/shipping details as raw JSON because the
	// official order fulfillment webhook payload varies by fulfillment partner
	// and carrier:
	// https://developers.hotmart.com/docs/pt-BR/2.0.0/webhook/order-fulfillment-webhook/
	Shipping json.RawMessage `json:"shipping,omitempty"`
}
```

WebhookOrderFulfillmentData is the typed payload for [EventOrderFulfillment].

**Campos:**

- `Transaction` (`string`) — tag ``json:"transaction"``: Transaction is the Hotmart transaction code.
- `Product` (`WebhookProduct`) — tag ``json:"product"``: Product identifies the physical product.
- `Buyer` (`WebhookBuyer`) — tag ``json:"buyer"``: Buyer holds buyer details.
- `Price` (`WebhookMoney`) — tag ``json:"price"``: Price holds the order monetary amount.
- `Shipping` (`json.RawMessage`) — tag ``json:"shipping,omitempty"``: Shipping preserves logistics/shipping details as raw JSON because the

#### `type WebhookProduct` (struct)

```go
type WebhookProduct struct {
	// ID is the numeric product ID.
	ID int64 `json:"id"`
	// UCode is the unique product UCode.
	UCode string `json:"ucode"`
	// Name is the product name.
	Name string `json:"name"`
	// WarrantyDate is the optional RFC 3339 warranty date string.
	WarrantyDate string `json:"warranty_date,omitempty"`
}
```

WebhookProduct identifies a product in a webhook payload.

**Campos:**

- `ID` (`int64`) — tag ``json:"id"``: ID is the numeric product ID.
- `UCode` (`string`) — tag ``json:"ucode"``: UCode is the unique product UCode.
- `Name` (`string`) — tag ``json:"name"``: Name is the product name.
- `WarrantyDate` (`string`) — tag ``json:"warranty_date,omitempty"``: WarrantyDate is the optional RFC 3339 warranty date string.

#### `type WebhookPurchase` (struct)

```go
type WebhookPurchase struct {
	// Transaction is the Hotmart transaction code.
	Transaction string `json:"transaction"`
	// Status is the transaction status.
	Status TransactionStatus `json:"status"`
	// OrderDate is when the order was created (Unix ms).
	OrderDate EpochMillis `json:"order_date"`
	// ApprovedDate is when the payment was approved (Unix ms).
	ApprovedDate EpochMillis `json:"approved_date"`
	// Price is the purchase price.
	Price WebhookMoney `json:"price"`
	// FullPrice is the full price before discounts, if present.
	FullPrice WebhookMoney `json:"full_price"`
}
```

WebhookPurchase holds purchase details inside PURCHASE_* webhook payloads.

**Campos:**

- `Transaction` (`string`) — tag ``json:"transaction"``: Transaction is the Hotmart transaction code.
- `Status` (`TransactionStatus`) — tag ``json:"status"``: Status is the transaction status.
- `OrderDate` (`EpochMillis`) — tag ``json:"order_date"``: OrderDate is when the order was created (Unix ms).
- `ApprovedDate` (`EpochMillis`) — tag ``json:"approved_date"``: ApprovedDate is when the payment was approved (Unix ms).
- `Price` (`WebhookMoney`) — tag ``json:"price"``: Price is the purchase price.
- `FullPrice` (`WebhookMoney`) — tag ``json:"full_price"``: FullPrice is the full price before discounts, if present.

#### `type WebhookPurchaseData` (struct)

```go
type WebhookPurchaseData struct {
	// Product identifies the purchased product.
	Product WebhookProduct `json:"product"`
	// Buyer holds buyer details.
	Buyer WebhookBuyer `json:"buyer"`
	// Purchase holds transaction and price details.
	Purchase WebhookPurchase `json:"purchase"`
}
```

WebhookPurchaseData is the typed payload for all 9 PURCHASE_* events.

**Campos:**

- `Product` (`WebhookProduct`) — tag ``json:"product"``: Product identifies the purchased product.
- `Buyer` (`WebhookBuyer`) — tag ``json:"buyer"``: Buyer holds buyer details.
- `Purchase` (`WebhookPurchase`) — tag ``json:"purchase"``: Purchase holds transaction and price details.

#### `type WebhookSubscriber` (struct)

```go
type WebhookSubscriber struct {
	// Code is the unique subscriber code.
	Code string `json:"code"`
	// Name is the subscriber's name.
	Name string `json:"name"`
	// Email is the subscriber's email address.
	Email string `json:"email"`
}
```

WebhookSubscriber identifies a subscriber in subscription webhook payloads.

**Campos:**

- `Code` (`string`) — tag ``json:"code"``: Code is the unique subscriber code.
- `Name` (`string`) — tag ``json:"name"``: Name is the subscriber's name.
- `Email` (`string`) — tag ``json:"email"``: Email is the subscriber's email address.

#### `type WebhookSubscription` (struct)

```go
type WebhookSubscription struct {
	// ID is the numeric subscription ID.
	ID int64 `json:"id"`
	// Status is the subscription status (Webhook spelling, e.g. CANCELED_BY_VENDOR).
	Status SubscriptionStatus `json:"status"`
	// Plan holds the subscribed plan details.
	Plan WebhookSubscriptionPlan `json:"plan"`
	// DateNextCharge is the next billing timestamp (Unix ms), if present.
	DateNextCharge EpochMillis `json:"date_next_charge"`
}
```

WebhookSubscription holds subscription metadata inside webhook payloads.

**Campos:**

- `ID` (`int64`) — tag ``json:"id"``: ID is the numeric subscription ID.
- `Status` (`SubscriptionStatus`) — tag ``json:"status"``: Status is the subscription status (Webhook spelling, e.g. CANCELED_BY_VENDOR).
- `Plan` (`WebhookSubscriptionPlan`) — tag ``json:"plan"``: Plan holds the subscribed plan details.
- `DateNextCharge` (`EpochMillis`) — tag ``json:"date_next_charge"``: DateNextCharge is the next billing timestamp (Unix ms), if present.

#### `type WebhookSubscriptionCancellationData` (struct)

```go
type WebhookSubscriptionCancellationData struct {
	// CancellationDate is when the subscription was canceled (Unix ms).
	CancellationDate EpochMillis `json:"cancellation_date"`
	// Product identifies the subscribed product.
	Product WebhookProduct `json:"product"`
	// Subscriber holds subscriber details.
	Subscriber WebhookSubscriber `json:"subscriber"`
	// Subscription holds subscription details.
	Subscription WebhookSubscription `json:"subscription"`
}
```

WebhookSubscriptionCancellationData is the typed payload for
[EventSubscriptionCancellation].

**Campos:**

- `CancellationDate` (`EpochMillis`) — tag ``json:"cancellation_date"``: CancellationDate is when the subscription was canceled (Unix ms).
- `Product` (`WebhookProduct`) — tag ``json:"product"``: Product identifies the subscribed product.
- `Subscriber` (`WebhookSubscriber`) — tag ``json:"subscriber"``: Subscriber holds subscriber details.
- `Subscription` (`WebhookSubscription`) — tag ``json:"subscription"``: Subscription holds subscription details.

#### `type WebhookSubscriptionPlan` (struct)

```go
type WebhookSubscriptionPlan struct {
	// ID is the numeric plan ID.
	ID int64 `json:"id"`
	// Name is the plan name.
	Name string `json:"name"`
	// OfferKey is the plan offer key, if present.
	OfferKey string `json:"offer_key,omitempty"`
}
```

WebhookSubscriptionPlan identifies a plan in subscription webhook payloads.

**Campos:**

- `ID` (`int64`) — tag ``json:"id"``: ID is the numeric plan ID.
- `Name` (`string`) — tag ``json:"name"``: Name is the plan name.
- `OfferKey` (`string`) — tag ``json:"offer_key,omitempty"``: OfferKey is the plan offer key, if present.

#### `type WebhookSwitchPlanData` (struct)

```go
type WebhookSwitchPlanData struct {
	// SwitchPlanDate is when the plan switch occurred (Unix ms).
	SwitchPlanDate EpochMillis `json:"switch_plan_date"`
	// Subscription holds subscription details.
	Subscription WebhookSubscription `json:"subscription"`
	// Plans lists the previous and new plans.
	Plans []WebhookSubscriptionPlan `json:"plans"`
}
```

WebhookSwitchPlanData is the typed payload for [EventSwitchPlan].

**Campos:**

- `SwitchPlanDate` (`EpochMillis`) — tag ``json:"switch_plan_date"``: SwitchPlanDate is when the plan switch occurred (Unix ms).
- `Subscription` (`WebhookSubscription`) — tag ``json:"subscription"``: Subscription holds subscription details.
- `Plans` (`[]WebhookSubscriptionPlan`) — tag ``json:"plans"``: Plans lists the previous and new plans.

#### `type WebhookUpdateChargeDateData` (struct)

```go
type WebhookUpdateChargeDateData struct {
	// Subscriber holds subscriber details.
	Subscriber WebhookSubscriber `json:"subscriber"`
	// Subscription holds updated subscription charge date details.
	Subscription WebhookSubscription `json:"subscription"`
}
```

WebhookUpdateChargeDateData is the typed payload for
[EventUpdateSubscriptionChargeDate].

**Campos:**

- `Subscriber` (`WebhookSubscriber`) — tag ``json:"subscriber"``: Subscriber holds subscriber details.
- `Subscription` (`WebhookSubscription`) — tag ``json:"subscription"``: Subscription holds updated subscription charge date details.

#### `type WriteResponseError` (struct)

```go
type WriteResponseError struct {
	// StatusCode is the 2xx HTTP status code returned by the server.
	StatusCode int
	// RequestID is the server-assigned request identifier, if present.
	RequestID string
	// Err is the underlying read, size-limit, or JSON decode error.
	Err error
}
```

WriteResponseError is returned when a write request (POST, PUT, PATCH,
DELETE) received a 2xx status code from the Hotmart API, indicating the
server accepted the mutation, but reading or decoding the response body
failed. It matches [ErrWriteResponseUnreadable] via [errors.Is] and unwraps
to the underlying read or decode cause.

**Campos:**

- `StatusCode` (`int`): StatusCode is the 2xx HTTP status code returned by the server.
- `RequestID` (`string`): RequestID is the server-assigned request identifier, if present.
- `Err` (`error`): Err is the underlying read, size-limit, or JSON decode error.

**Métodos:**

```go
func (e *WriteResponseError) Error() string
```

- **Retornos:** `string`

Error implements the error interface.

```go
func (e *WriteResponseError) Is(target error) bool
```

- **Parâmetros:** `target error`
- **Retornos:** `bool`

Is reports whether target is [ErrWriteResponseUnreadable].

```go
func (e *WriteResponseError) Unwrap() error
```

- **Retornos:** `error`

Unwrap returns the underlying read or decode error.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/hotmart/examples/basic"
```

Command basic demonstrates calling the Hotmart Developers API using
environment variables via [hotmart.NewClientFromEnv].

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/hotmart/examples/oauth2"
```

Command oauth2 demonstrates configuring Hotmart OAuth 2.0 client credentials
explicitly and iterating over sales history.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/hotmart/examples/webhook"
```

Command webhook demonstrates receiving and validating Hotmart Webhook v2.0.0
deliveries using X-HOTMART-HOTTOK in constant time.

## Pacote `hotmarttest`

```go
import "github.com/promovaweb/go-sdk/connectors/hotmart/hotmarttest"
```

Package hotmarttest provides a strict in-memory fake Hotmart API server
and webhook header helpers for testing code that uses package [hotmart]
without network access.

Create a [Server] with [NewServer] inside a test; it is closed automatically
via [testing.TB.Cleanup]. Obtain a configured [*hotmart.Client] with
[Server.Client], inspect recorded HTTP calls with [Server.Requests], or
override individual routes with [Server.Handle].

### Constantes

- `DefaultAccessToken` = `"test-access-token"`: DefaultAccessToken is the default Bearer access token issued by [Server].
- `DefaultClientID` = `"test-client-id"`: DefaultClientID is the default OAuth 2.0 client_id accepted by [Server].
- `DefaultClientSecret` = `"test-client-secret"`: DefaultClientSecret is the default OAuth 2.0 client_secret accepted by [Server].

### Funções

```go
func WebhookHeaders(hottok hotmart.Secret) http.Header
```

- **Parâmetros:** `hottok hotmart.Secret`
- **Retornos:** `http.Header`

WebhookHeaders returns an [http.Header] containing [hotmart.DefaultWebhookHeader]
("X-HOTMART-HOTTOK") set to hottok. The returned header can be passed
directly to [hotmart.VerifyWebhook] or [hotmart.ParseWebhook].

### Tipos

#### `type Option` (named)

```go
type Option func(*Server)
```

Option configures a [Server] created by [NewServer].

**Construtores:**

```go
func WithAccessToken(token string) Option
```

- **Parâmetros:** `token string`
- **Retornos:** `Option`

WithAccessToken overrides the expected Bearer access token on [Server].

```go
func WithCredentials(clientID, clientSecret string) Option
```

- **Parâmetros:** `clientID string`, `clientSecret string`
- **Retornos:** `Option`

WithCredentials overrides the OAuth 2.0 client_id and client_secret accepted
by the fake token endpoint.

#### `type RecordedRequest` (struct)

```go
type RecordedRequest struct {
	// Method is the HTTP request method.
	Method string
	// Path is the decoded URL path.
	Path string
	// Query is a copy of the parsed URL query parameters.
	Query url.Values
	// Header is a copy of the incoming HTTP headers.
	Header http.Header
	// Body is a copy of the raw request body bytes.
	Body []byte
}
```

RecordedRequest captures a single HTTP request received by [Server].

**Campos:**

- `Method` (`string`): Method is the HTTP request method.
- `Path` (`string`): Path is the decoded URL path.
- `Query` (`url.Values`): Query is a copy of the parsed URL query parameters.
- `Header` (`http.Header`): Header is a copy of the incoming HTTP headers.
- `Body` (`[]byte`): Body is a copy of the raw request body bytes.

#### `type Server` (struct)

```go
type Server struct {
	// srv is the underlying httptest server.
	srv *httptest.Server
	// clientID is the expected OAuth 2.0 client_id.
	clientID string
	// clientSecret is the expected OAuth 2.0 client_secret.
	clientSecret string
	// accessToken is the issued and accepted Bearer access token.
	accessToken string

	// mu guards overrides and requests.
	mu sync.Mutex
	// overrides maps "METHOD /path" keys to custom handlers.
	overrides map[string]http.HandlerFunc
	// requests stores all received HTTP requests in arrival order.
	requests []RecordedRequest
}
```

Server is a strict in-memory fake Hotmart Developers API server backed by
[httptest.Server]. It enforces authentication, validates HTTP methods,
paths, and JSON bodies (rejecting unknown fields), and supports per-route
overrides via [Server.Handle].

**Construtores:**

```go
func NewServer(tb testing.TB, opts ...Option) *Server
```

- **Parâmetros:** `tb testing.TB`, `opts ...Option`
- **Retornos:** `*Server`

NewServer starts a strict fake Hotmart API server and registers [Server.Close]
with tb.Cleanup when tb is non-nil.

**Métodos:**

```go
func (s *Server) Client(opts ...hotmart.Option) *hotmart.Client
```

- **Parâmetros:** `opts ...hotmart.Option`
- **Retornos:** `*hotmart.Client`

Client returns a [*hotmart.Client] preconfigured to talk to s using OAuth 2.0
[hotmart.ClientCredentials] and no automatic retries. Extra opts may override
any setting.

```go
func (s *Server) Close()
```

Close shuts down the underlying [httptest.Server].

```go
func (s *Server) Handle(method, path string, h http.HandlerFunc)
```

- **Parâmetros:** `method string`, `path string`, `h http.HandlerFunc`

Handle registers a custom handler for the exact method and path (for example,
"GET", "/user/api/v1/me"). Passing nil removes any override.

```go
func (s *Server) Requests() []RecordedRequest
```

- **Retornos:** `[]RecordedRequest`

Requests returns a copy of all HTTP requests received by s so far.

```go
func (s *Server) ResetRequests()
```

ResetRequests clears the recorded request history.

```go
func (s *Server) TokenURL() string
```

- **Retornos:** `string`

TokenURL returns the fake OAuth 2.0 token endpoint URL.

```go
func (s *Server) URL() string
```

- **Retornos:** `string`

URL returns the base URL of the fake server (for example, "http://127.0.0.1:12345").

