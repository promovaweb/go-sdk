# Referência Completa de API — `github.com/promovaweb/go-sdk/connectors/eduzz`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 5 pacote(s), 211 tipo(s), 39 função(ões), 254 método(s), 5 constante(s), 14 variável(is)

## Pacote `eduzz`

```go
import "github.com/promovaweb/go-sdk/connectors/eduzz"
```

Package eduzz provides a Go client for the Eduzz Public API
(https://api.eduzz.com), covering Accounts, MyEduzz, Checkout Sun, Nutror,
Alpaclass, Blinket, HeyCamp, SafeVideo, Webhooks, and OAuth 2.0.

# Authentication

Eduzz authenticates API calls with Bearer tokens via OAuth 2.0
(client_credentials or authorization_code) or a personal token from
console.eduzz.com. Because Eduzz allows only one active token per
application, generating a new token invalidates previous ones; multi-server
deployments should configure a shared [TokenStore] on
[ClientCredentialsConfig].

# Concurrency and Safety

A [Client] is safe for concurrent use by multiple goroutines. Mutating
operations that affect billing, delete data, or send messages to people
never retry automatically. Monetary values use [Money] and [Decimal] instead
of float64, and date query filters are always formatted in UTC with a "Z"
suffix.

### Constantes

- `DefaultAuthorizeURL` = `"https://accounts.eduzz.com/oauth/authorize"`: DefaultAuthorizeURL is the Eduzz OAuth 2.0 browser authorization endpoint.
- `DefaultMaxWebhookBytes` (`int64`) = `1 << 20`: DefaultMaxWebhookBytes is the default maximum webhook payload size (1 MiB).
- `DefaultTokenURL` = `"https://accounts-api.eduzz.com/oauth/token"`: DefaultTokenURL is the Eduzz OAuth 2.0 token exchange endpoint.
- `DefaultWebhookHeader` = `"x-signature"`: DefaultWebhookHeader is the HTTP header carrying the Eduzz webhook HMAC-SHA256
- `Version` = `"0.2.3"`: Version is the semantic version of the eduzz module.

### Variáveis e Erros

- `ErrBadRequest`: ErrBadRequest matches HTTP 400 Bad Request responses.
- `ErrConflict`: ErrConflict matches HTTP 409 Conflict responses.
- `ErrForbidden`: ErrForbidden matches HTTP 403 Forbidden responses.
- `ErrInvalidSignature`: ErrInvalidSignature is returned by [VerifyWebhook], [ParseWebhook], and
- `ErrMissingCredentials`: ErrMissingCredentials is returned by [NewClientFromEnv] when neither
- `ErrNotFound`: ErrNotFound matches HTTP 404 Not Found responses.
- `ErrRateLimited`: ErrRateLimited matches HTTP 429 Too Many Requests responses.
- `ErrRedactedTokenInStore`: ErrRedactedTokenInStore is returned when a [TokenStore] returns a token whose
- `ErrResponseTooLarge`: ErrResponseTooLarge is returned when a response body exceeds the configured
- `ErrServer`: ErrServer matches HTTP 5xx server error responses.
- `ErrUnauthorized`: ErrUnauthorized matches HTTP 401 Unauthorized responses.
- `ErrUnprocessableEntity`: ErrUnprocessableEntity matches HTTP 422 Unprocessable Entity responses.
- `ErrWebhookPayloadTooLarge`: ErrWebhookPayloadTooLarge is returned when a webhook payload exceeds the
- `ErrWriteResponseUnreadable`: ErrWriteResponseUnreadable is returned when a write or side-effecting

### Funções

```go
func AuthorizeURL(cfg AuthorizeURLConfig) (string, error)
```

- **Parâmetros:** `cfg AuthorizeURLConfig`
- **Retornos:** `string`, `error`

AuthorizeURL builds the Eduzz OAuth 2.0 authorization URL for the
authorization_code flow. It follows the official parameter table using
response_type=code and redirectTo.

```go
func FormatUTC(t time.Time) string
```

- **Parâmetros:** `t time.Time`
- **Retornos:** `string`

FormatUTC formats t in UTC using RFC 3339 with the mandatory "Z" suffix
required by Eduzz date filter parameters.

```go
func VerifyWebhook(payload []byte, header http.Header, secret Secret, opts ...WebhookOption) error
```

- **Parâmetros:** `payload []byte`, `header http.Header`, `secret Secret`, `opts ...WebhookOption`
- **Retornos:** `error`

VerifyWebhook validates the hexadecimal HMAC-SHA256 signature in the
x-signature header over the raw payload bytes using constant-time comparison.
Eduzz signs the raw body directly without a prefix or timestamp header.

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
	// if any.
	Message string
	// Link is the documentation or support URL returned by the Eduzz API, if any.
	Link string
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

APIError represents an HTTP error response returned by the Eduzz API.

**Campos:**

- `StatusCode` (`int`): StatusCode is the HTTP status code returned by the server.
- `Code` (`string`): Code is the machine-readable error code parsed from the response body, if
- `Message` (`string`): Message is the human-readable error message parsed from the response body,
- `Link` (`string`): Link is the documentation or support URL returned by the Eduzz API, if any.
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

#### `type AccountUser` (struct)

```go
type AccountUser struct {
	// ID is the user UUID.
	ID string `json:"id"`
	// Name is the user's full name.
	Name string `json:"name"`
	// Email is the user's email address.
	Email string `json:"email"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

AccountUser represents the authenticated Eduzz user returned by
GET /accounts/v1/me.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the user UUID.
- `Name` (`string`) — tag ``json:"name"``: Name is the user's full name.
- `Email` (`string`) — tag ``json:"email"``: Email is the user's email address.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API.

**Métodos:**

```go
func (v AccountUser) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [AccountUser] merged with any unknown fields preserved in Extra.

```go
func (v *AccountUser) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [AccountUser] and preserves unknown JSON keys in Extra.

#### `type AccountsService` (struct)

```go
type AccountsService struct {
	// client is the owning Eduzz API client.
	client *Client
}
```

AccountsService provides access to authenticated account endpoints under
/accounts/v1.

**Métodos:**

```go
func (s *AccountsService) Me(ctx context.Context) (AccountUser, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `AccountUser`, `*Response`, `error`

Me returns the profile of the currently authenticated Eduzz user
(GET /accounts/v1/me).

#### `type AddBlinketAttendanceInput` (struct)

```go
type AddBlinketAttendanceInput struct {
	// EventID is the target event UUID.
	EventID string `json:"eventId"`
	// TicketID is the target ticket UUID.
	TicketID string `json:"ticketId"`
	// Name is the participant's full name.
	Name string `json:"name"`
	// Document is the participant's CPF or passport.
	Document string `json:"document"`
	// DocumentType is "cpf" or "passport".
	DocumentType string `json:"documentType"`
	// Email is the participant's email address.
	Email string `json:"email"`
	// Phone is the participant's phone number.
	Phone string `json:"phone"`
	// UseStock reports whether adding this participant consumes ticket stock.
	UseStock bool `json:"useStock"`
}
```

AddBlinketAttendanceInput is the request payload for
POST /blinket/v1/attendance-list/add-manually.

**Campos:**

- `EventID` (`string`) — tag ``json:"eventId"``: EventID is the target event UUID.
- `TicketID` (`string`) — tag ``json:"ticketId"``: TicketID is the target ticket UUID.
- `Name` (`string`) — tag ``json:"name"``: Name is the participant's full name.
- `Document` (`string`) — tag ``json:"document"``: Document is the participant's CPF or passport.
- `DocumentType` (`string`) — tag ``json:"documentType"``: DocumentType is "cpf" or "passport".
- `Email` (`string`) — tag ``json:"email"``: Email is the participant's email address.
- `Phone` (`string`) — tag ``json:"phone"``: Phone is the participant's phone number.
- `UseStock` (`bool`) — tag ``json:"useStock"``: UseStock reports whether adding this participant consumes ticket stock.

#### `type AdditionalCharge` (struct)

```go
type AdditionalCharge struct {
	// ID is the created additional charge identifier.
	ID string `json:"id"`
	// OriginKey is the origin reference key.
	OriginKey string `json:"originKey"`
	// SubscriptionID is the target subscription identifier.
	SubscriptionID string `json:"subscriptionId"`
	// Status is the charge status ("pending", "paid", "canceled").
	Status string `json:"status"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

AdditionalCharge is the response from
POST /myeduzz/v1/subscriptions/additional-charges.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the created additional charge identifier.
- `OriginKey` (`string`) — tag ``json:"originKey"``: OriginKey is the origin reference key.
- `SubscriptionID` (`string`) — tag ``json:"subscriptionId"``: SubscriptionID is the target subscription identifier.
- `Status` (`string`) — tag ``json:"status"``: Status is the charge status ("pending", "paid", "canceled").
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API.

**Métodos:**

```go
func (v AdditionalCharge) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [AdditionalCharge] merged with any unknown fields preserved in Extra.

```go
func (v *AdditionalCharge) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [AdditionalCharge] and preserves unknown JSON keys in Extra.

#### `type AdditionalChargeInput` (struct)

```go
type AdditionalChargeInput struct {
	// SubscriptionID is the target subscription identifier.
	SubscriptionID string `json:"subscriptionId"`
	// OriginKey is the caller-defined origin reference key.
	OriginKey string `json:"originKey"`
	// ReferenceDate is the billing reference date (YYYY-MM-DD or UTC RFC 3339).
	ReferenceDate string `json:"referenceDate"`
	// PaymentStatusCallbackURL is the webhook callback URL for charge status updates.
	PaymentStatusCallbackURL string `json:"paymentStatusCallbackUrl"`
	// ContentID is the associated Eduzz content/product ID.
	ContentID string `json:"contentId"`
	// Price is the exact monetary amount to add to the next invoice.
	Price Money `json:"price"`
	// Description is the charge description shown on the invoice.
	Description string `json:"description"`
}
```

AdditionalChargeInput is the request payload for
POST /myeduzz/v1/subscriptions/additional-charges.

**Campos:**

- `SubscriptionID` (`string`) — tag ``json:"subscriptionId"``: SubscriptionID is the target subscription identifier.
- `OriginKey` (`string`) — tag ``json:"originKey"``: OriginKey is the caller-defined origin reference key.
- `ReferenceDate` (`string`) — tag ``json:"referenceDate"``: ReferenceDate is the billing reference date (YYYY-MM-DD or UTC RFC 3339).
- `PaymentStatusCallbackURL` (`string`) — tag ``json:"paymentStatusCallbackUrl"``: PaymentStatusCallbackURL is the webhook callback URL for charge status updates.
- `ContentID` (`string`) — tag ``json:"contentId"``: ContentID is the associated Eduzz content/product ID.
- `Price` (`Money`) — tag ``json:"price"``: Price is the exact monetary amount to add to the next invoice.
- `Description` (`string`) — tag ``json:"description"``: Description is the charge description shown on the invoice.

#### `type Affiliate` (struct)

```go
type Affiliate struct {
	// ID is the affiliation identifier.
	ID string `json:"id"`
	// Status is the affiliation status ("approved", "canceled", "pending", "removed").
	Status string `json:"status"`
	// RequestedAt is when affiliation was requested.
	RequestedAt string `json:"requestedAt"`
	// ApprovedAt is when affiliation was approved.
	ApprovedAt string `json:"approvedAt"`
	// UpdatedAt is when the record was last updated.
	UpdatedAt string `json:"updatedAt"`
	// CreatedAt is when the record was created.
	CreatedAt string `json:"createdAt"`
	// Product identifies the promoted product.
	Product SalePartyRef `json:"product"`
	// Customer identifies the affiliate user.
	Customer SalePartyRef `json:"customer"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Affiliate represents an affiliate relationship returned by
GET /myeduzz/v1/affiliates.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the affiliation identifier.
- `Status` (`string`) — tag ``json:"status"``: Status is the affiliation status ("approved", "canceled", "pending", "removed").
- `RequestedAt` (`string`) — tag ``json:"requestedAt"``: RequestedAt is when affiliation was requested.
- `ApprovedAt` (`string`) — tag ``json:"approvedAt"``: ApprovedAt is when affiliation was approved.
- `UpdatedAt` (`string`) — tag ``json:"updatedAt"``: UpdatedAt is when the record was last updated.
- `CreatedAt` (`string`) — tag ``json:"createdAt"``: CreatedAt is when the record was created.
- `Product` (`SalePartyRef`) — tag ``json:"product"``: Product identifies the promoted product.
- `Customer` (`SalePartyRef`) — tag ``json:"customer"``: Customer identifies the affiliate user.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API.

**Métodos:**

```go
func (v Affiliate) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [Affiliate] merged with any unknown fields preserved in Extra.

```go
func (v *Affiliate) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [Affiliate] and preserves unknown JSON keys in Extra.

#### `type AlpaclassCourse` (struct)

```go
type AlpaclassCourse struct {
	// ID is the course identifier.
	ID string `json:"id"`
	// Name is the course name.
	Name string `json:"name"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

AlpaclassCourse represents an Alpaclass course reference.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the course identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the course name.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API.

**Métodos:**

```go
func (v AlpaclassCourse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [AlpaclassCourse] merged with any unknown fields preserved in Extra.

```go
func (v *AlpaclassCourse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [AlpaclassCourse] and preserves unknown JSON keys in Extra.

#### `type AlpaclassDelivery` (struct)

```go
type AlpaclassDelivery struct {
	// ID is the delivery identifier.
	ID string `json:"id"`
	// Name is the delivery name.
	Name string `json:"name"`
	// Platform is the source platform ("eduzz", "dmg", "hotmart", "kiwifi", "tmb", "api").
	Platform string `json:"platform"`
	// PlatformProductID is the product ID on the source platform (returned by GetDelivery).
	PlatformProductID string `json:"platformProductId,omitempty"`
	// PlatformOfferID is the optional offer ID on the source platform.
	PlatformOfferID string `json:"platformOfferId,omitempty"`
	// IsActive reports whether the delivery is active.
	IsActive bool `json:"isActive"`
	// IsSubscription reports whether the delivery is subscription-based.
	IsSubscription bool `json:"isSubscription"`
	// AutoRemoveAccess reports whether access is removed automatically (returned by GetDelivery).
	AutoRemoveAccess bool `json:"autoRemoveAccess,omitempty"`
	// Tags lists tags applied by this delivery (returned by GetDelivery).
	Tags []string `json:"tags,omitempty"`
	// EndsAfter is the access duration in days (returned by GetDelivery).
	EndsAfter int `json:"endsAfter,omitempty"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

AlpaclassDelivery is the central Alpaclass delivery type returned by
ListDeliveries and GetDelivery.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the delivery identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the delivery name.
- `Platform` (`string`) — tag ``json:"platform"``: Platform is the source platform ("eduzz", "dmg", "hotmart", "kiwifi", "tmb", "api").
- `PlatformProductID` (`string`) — tag ``json:"platformProductId,omitempty"``: PlatformProductID is the product ID on the source platform (returned by GetDelivery).
- `PlatformOfferID` (`string`) — tag ``json:"platformOfferId,omitempty"``: PlatformOfferID is the optional offer ID on the source platform.
- `IsActive` (`bool`) — tag ``json:"isActive"``: IsActive reports whether the delivery is active.
- `IsSubscription` (`bool`) — tag ``json:"isSubscription"``: IsSubscription reports whether the delivery is subscription-based.
- `AutoRemoveAccess` (`bool`) — tag ``json:"autoRemoveAccess,omitempty"``: AutoRemoveAccess reports whether access is removed automatically (returned by GetDelivery).
- `Tags` (`[]string`) — tag ``json:"tags,omitempty"``: Tags lists tags applied by this delivery (returned by GetDelivery).
- `EndsAfter` (`int`) — tag ``json:"endsAfter,omitempty"``: EndsAfter is the access duration in days (returned by GetDelivery).
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API.

**Métodos:**

```go
func (v AlpaclassDelivery) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [AlpaclassDelivery] merged with any unknown fields preserved in Extra.

```go
func (v *AlpaclassDelivery) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [AlpaclassDelivery] and preserves unknown JSON keys in Extra.

#### `type AlpaclassEnrollment` (struct)

```go
type AlpaclassEnrollment struct {
	// ID is the enrollment identifier.
	ID string `json:"id"`
	// CreatedAt is when the enrollment was created.
	CreatedAt string `json:"createdAt"`
	// CertificateURL is the optional certificate URL.
	CertificateURL string `json:"certificateUrl,omitempty"`
	// Progress is the course completion percentage.
	Progress Decimal `json:"progress"`
	// Course identifies the enrolled course.
	Course AlpaclassCourse `json:"course"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

AlpaclassEnrollment represents a student's enrollment in an Alpaclass course.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the enrollment identifier.
- `CreatedAt` (`string`) — tag ``json:"createdAt"``: CreatedAt is when the enrollment was created.
- `CertificateURL` (`string`) — tag ``json:"certificateUrl,omitempty"``: CertificateURL is the optional certificate URL.
- `Progress` (`Decimal`) — tag ``json:"progress"``: Progress is the course completion percentage.
- `Course` (`AlpaclassCourse`) — tag ``json:"course"``: Course identifies the enrolled course.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API.

**Métodos:**

```go
func (v AlpaclassEnrollment) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [AlpaclassEnrollment] merged with any unknown fields preserved in Extra.

```go
func (v *AlpaclassEnrollment) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [AlpaclassEnrollment] and preserves unknown JSON keys in Extra.

#### `type AlpaclassService` (struct)

```go
type AlpaclassService struct {
	// client is the owning Eduzz API client.
	client *Client
}
```

AlpaclassService provides access to Alpaclass producer endpoints under
/alpaclass/v1.

**Métodos:**

```go
func (s *AlpaclassService) CreateStudent(ctx context.Context, teamID string, in CreateAlpaclassStudentInput) (AlpaclassStudent, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `teamID string`, `in CreateAlpaclassStudentInput`
- **Retornos:** `AlpaclassStudent`, `*Response`, `error`

CreateStudent creates a student in a school
(POST /alpaclass/v1/producer/teams/{teamId}/students).

This operation creates a student enrollment record and may notify the
student; it is never retried automatically.

```go
func (s *AlpaclassService) GetDelivery(ctx context.Context, teamID, deliveryID string) (AlpaclassDelivery, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `teamID string`, `deliveryID string`
- **Retornos:** `AlpaclassDelivery`, `*Response`, `error`

GetDelivery returns details for a single delivery
(GET /alpaclass/v1/producer/teams/{teamId}/deliveries/{deliveryId}).

```go
func (s *AlpaclassService) GetStudent(ctx context.Context, teamID, studentID string) (AlpaclassStudent, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `teamID string`, `studentID string`
- **Retornos:** `AlpaclassStudent`, `*Response`, `error`

GetStudent returns details for a single student
(GET /alpaclass/v1/producer/teams/{teamId}/students/{studentId}).

```go
func (s *AlpaclassService) ListDeliveries(ctx context.Context, teamID string, opts ListAlpaclassDeliveriesOptions) (Page[AlpaclassDelivery], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `teamID string`, `opts ListAlpaclassDeliveriesOptions`
- **Retornos:** `Page[AlpaclassDelivery]`, `*Response`, `error`

ListDeliveries lists deliveries for a school
(GET /alpaclass/v1/producer/teams/{teamId}/deliveries).

```go
func (s *AlpaclassService) ListDeliveryCourses(ctx context.Context, teamID, deliveryID string, opts ListAlpaclassDeliveriesOptions) (Page[AlpaclassCourse], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `teamID string`, `deliveryID string`, `opts ListAlpaclassDeliveriesOptions`
- **Retornos:** `Page[AlpaclassCourse]`, `*Response`, `error`

ListDeliveryCourses lists courses linked to a delivery
(GET /alpaclass/v1/producer/teams/{teamId}/deliveries/{deliveryId}/courses).

```go
func (s *AlpaclassService) ListStudentEnrollments(ctx context.Context, teamID, studentID string, opts PageOptions) (Page[AlpaclassEnrollment], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `teamID string`, `studentID string`, `opts PageOptions`
- **Retornos:** `Page[AlpaclassEnrollment]`, `*Response`, `error`

ListStudentEnrollments returns a paginated page of a student's enrollments
(GET /alpaclass/v1/producer/teams/{teamId}/students/{studentId}/enrollments).

```go
func (s *AlpaclassService) ListStudents(ctx context.Context, teamID string, opts ListAlpaclassStudentsOptions) (Page[AlpaclassStudent], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `teamID string`, `opts ListAlpaclassStudentsOptions`
- **Retornos:** `Page[AlpaclassStudent]`, `*Response`, `error`

ListStudents lists students of a school
(GET /alpaclass/v1/producer/teams/{teamId}/students).

```go
func (s *AlpaclassService) ListTeams(ctx context.Context, opts ListAlpaclassTeamsOptions) (ItemsEnvelope[AlpaclassTeam], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListAlpaclassTeamsOptions`
- **Retornos:** `ItemsEnvelope[AlpaclassTeam]`, `*Response`, `error`

ListTeams lists the producer's Alpaclass schools
(GET /alpaclass/v1/producer/teams).

```go
func (s *AlpaclassService) ReplaceEnrollmentCertificate(ctx context.Context, teamSlug, enrollmentID string, in ReplaceAlpaclassCertificateInput) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `teamSlug string`, `enrollmentID string`, `in ReplaceAlpaclassCertificateInput`
- **Retornos:** `*Response`, `error`

ReplaceEnrollmentCertificate replaces a student's certificate with an
external certificate URL
(POST /alpaclass/v1/producer/teams/{teamSlug}/enrollments/{enrollmentId}/certificate).

This operation mutates student enrollment records and is never retried
automatically.

```go
func (s *AlpaclassService) SetStudentPendingDocuments(ctx context.Context, teamID, studentID string, in SetAlpaclassPendingDocumentsInput) (AlpaclassStudent, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `teamID string`, `studentID string`, `in SetAlpaclassPendingDocumentsInput`
- **Retornos:** `AlpaclassStudent`, `*Response`, `error`

SetStudentPendingDocuments sets a student's pending-documents flag
(PUT /alpaclass/v1/producer/teams/{teamId}/students/{studentId}/pending-documents).

This operation mutates student access state and is never retried automatically.

```go
func (s *AlpaclassService) StudentsIter(ctx context.Context, teamID string, opts ListAlpaclassStudentsOptions) iter.Seq2[AlpaclassStudent, error]
```

- **Parâmetros:** `ctx context.Context`, `teamID string`, `opts ListAlpaclassStudentsOptions`
- **Retornos:** `iter.Seq2[AlpaclassStudent, error]`

StudentsIter returns an iterator over all students in teamID matching opts.

#### `type AlpaclassStudent` (struct)

```go
type AlpaclassStudent struct {
	// ID is the student identifier.
	ID string `json:"id"`
	// Name is the student's full name.
	Name string `json:"name"`
	// Email is the student's email address.
	Email string `json:"email"`
	// Document is the student's tax document, when returned.
	Document string `json:"document,omitempty"`
	// Phone is the student's phone number, when returned.
	Phone string `json:"phone,omitempty"`
	// PendingDocuments reports whether the student has pending documents.
	PendingDocuments bool `json:"pendingDocuments,omitempty"`
	// CreatedAt is the creation timestamp returned by ListStudents.
	CreatedAt string `json:"createdAt,omitempty"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

AlpaclassStudent is the central Alpaclass student type returned by
ListStudents, GetStudent, CreateStudent, and SetStudentPendingDocuments.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the student identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the student's full name.
- `Email` (`string`) — tag ``json:"email"``: Email is the student's email address.
- `Document` (`string`) — tag ``json:"document,omitempty"``: Document is the student's tax document, when returned.
- `Phone` (`string`) — tag ``json:"phone,omitempty"``: Phone is the student's phone number, when returned.
- `PendingDocuments` (`bool`) — tag ``json:"pendingDocuments,omitempty"``: PendingDocuments reports whether the student has pending documents.
- `CreatedAt` (`string`) — tag ``json:"createdAt,omitempty"``: CreatedAt is the creation timestamp returned by ListStudents.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API.

**Métodos:**

```go
func (v AlpaclassStudent) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [AlpaclassStudent] merged with any unknown fields preserved in Extra.

```go
func (v *AlpaclassStudent) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [AlpaclassStudent] and preserves unknown JSON keys in Extra.

#### `type AlpaclassTeam` (struct)

```go
type AlpaclassTeam struct {
	// ID is the team identifier.
	ID string `json:"id"`
	// Name is the team display name.
	Name string `json:"name"`
	// URL is the school URL.
	URL string `json:"url"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

AlpaclassTeam represents a school (team) owned by the producer.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the team identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the team display name.
- `URL` (`string`) — tag ``json:"url"``: URL is the school URL.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API.

**Métodos:**

```go
func (v AlpaclassTeam) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [AlpaclassTeam] merged with any unknown fields preserved in Extra.

```go
func (v *AlpaclassTeam) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [AlpaclassTeam] and preserves unknown JSON keys in Extra.

#### `type AssignAttendanceTagInput` (struct)

```go
type AssignAttendanceTagInput struct {
	// AttendanceIDs lists participant IDs to tag.
	AttendanceIDs []string `json:"attendanceIds"`
	// AttendanceEmails lists participant emails to tag.
	AttendanceEmails []string `json:"attendanceEmails"`
}
```

AssignAttendanceTagInput is the request payload for
POST /blinket/v2/attendance-tags/{id}/attendance-list.

**Campos:**

- `AttendanceIDs` (`[]string`) — tag ``json:"attendanceIds"``: AttendanceIDs lists participant IDs to tag.
- `AttendanceEmails` (`[]string`) — tag ``json:"attendanceEmails"``: AttendanceEmails lists participant emails to tag.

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
on each request attempt. When the server responds with HTTP 401 and source
caches tokens (such as [ClientCredentials]), the cached token is discarded;
idempotent requests retry once with a freshly fetched token while write
operations never retry automatically.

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

#### `type AuthorizeURLConfig` (struct)

```go
type AuthorizeURLConfig struct {
	// AuthorizeURL overrides [DefaultAuthorizeURL] when non-empty.
	AuthorizeURL string
	// ClientID is the OAuth 2.0 client identifier.
	ClientID string
	// RedirectTo is the callback URL registered in console.eduzz.com (sent as
	// the "redirectTo" query parameter per the Eduzz parameter table).
	RedirectTo string
	// Scope is an optional space-separated scope list.
	Scope string
	// State is an optional opaque CSRF state parameter echoed back on redirect.
	State string
}
```

AuthorizeURLConfig configures the Eduzz OAuth 2.0 browser authorization URL
built by [AuthorizeURL].

**Campos:**

- `AuthorizeURL` (`string`): AuthorizeURL overrides [DefaultAuthorizeURL] when non-empty.
- `ClientID` (`string`): ClientID is the OAuth 2.0 client identifier.
- `RedirectTo` (`string`): RedirectTo is the callback URL registered in console.eduzz.com (sent as
- `Scope` (`string`): Scope is an optional space-separated scope list.
- `State` (`string`): State is an optional opaque CSRF state parameter echoed back on redirect.

#### `type BlinketAddress` (struct)

```go
type BlinketAddress struct {
	// Place is the venue name.
	Place string `json:"place"`
	// Country is the country name.
	Country string `json:"country"`
	// State is the state code or name.
	State string `json:"state"`
	// City is the city name.
	City string `json:"city"`
	// District is the neighborhood/district.
	District string `json:"district"`
	// Street is the street name.
	Street string `json:"street"`
	// Complement is the address complement.
	Complement string `json:"complement"`
	// Number is the street number.
	Number string `json:"number"`
	// Zip is the postal code.
	Zip string `json:"zip"`
	// MapURL is the map link for the venue.
	MapURL string `json:"mapUrl"`
	// Geolocation holds latitude and longitude coordinates.
	Geolocation BlinketGeolocation `json:"geolocation"`
}
```

BlinketAddress describes the physical venue of a [BlinketEvent].

**Campos:**

- `Place` (`string`) — tag ``json:"place"``: Place is the venue name.
- `Country` (`string`) — tag ``json:"country"``: Country is the country name.
- `State` (`string`) — tag ``json:"state"``: State is the state code or name.
- `City` (`string`) — tag ``json:"city"``: City is the city name.
- `District` (`string`) — tag ``json:"district"``: District is the neighborhood/district.
- `Street` (`string`) — tag ``json:"street"``: Street is the street name.
- `Complement` (`string`) — tag ``json:"complement"``: Complement is the address complement.
- `Number` (`string`) — tag ``json:"number"``: Number is the street number.
- `Zip` (`string`) — tag ``json:"zip"``: Zip is the postal code.
- `MapURL` (`string`) — tag ``json:"mapUrl"``: MapURL is the map link for the venue.
- `Geolocation` (`BlinketGeolocation`) — tag ``json:"geolocation"``: Geolocation holds latitude and longitude coordinates.

#### `type BlinketAttendance` (struct)

```go
type BlinketAttendance struct {
	// ID is the attendance UUID.
	ID string `json:"id"`
	// InviteKey is the public ticket invite key.
	InviteKey string `json:"inviteKey"`
	// Name is the participant's full name.
	Name string `json:"name"`
	// Email is the participant's email address.
	Email string `json:"email"`
	// Document is the participant's tax or passport document.
	Document string `json:"document"`
	// DocumentType is the document type ("cpf" or "passport").
	DocumentType string `json:"documentType"`
	// Phone is the participant phone (returned by list and update endpoints).
	Phone string `json:"phone,omitempty"`
	// PhoneNumber is the participant phone (returned by AddAttendanceManually).
	PhoneNumber string `json:"phoneNumber,omitempty"`
	// Status is the ticket status ("confirmed", "locked", "presence_confirmed", "paid", "refunded").
	Status string `json:"status"`
	// TicketID is the ticket UUID.
	TicketID string `json:"ticketId,omitempty"`
	// TicketName is the ticket category name.
	TicketName string `json:"ticketName,omitempty"`
	// CheckinDate is when the participant checked in.
	CheckinDate string `json:"checkinDate,omitempty"`
	// ManuallyCreated reports whether the attendance was added manually.
	ManuallyCreated bool `json:"manuallyCreated"`
	// FromSqueeze reports whether the attendance originated from a squeeze page.
	FromSqueeze bool `json:"fromSqueeze,omitempty"`
	// EduzzID is the participant Eduzz user ID.
	EduzzID string `json:"eduzzId"`
	// FirstEduzzID is the original purchaser Eduzz user ID.
	FirstEduzzID string `json:"firstEduzzId,omitempty"`
	// InvoiceID is the linked invoice identifier.
	InvoiceID string `json:"invoiceId"`
	// EventID is the parent event UUID.
	EventID string `json:"eventId,omitempty"`
	// CreatedAt is when the attendance was created.
	CreatedAt string `json:"createdAt,omitempty"`
	// ModifiedAt is when the attendance was last modified.
	ModifiedAt string `json:"modifiedAt"`
	// InvoiceCustomerName is the invoice buyer name.
	InvoiceCustomerName string `json:"invoiceCustomerName,omitempty"`
	// InvoiceCustomerEmail is the invoice buyer email.
	InvoiceCustomerEmail string `json:"invoiceCustomerEmail,omitempty"`
	// InvoiceCustomerEduzzID is the invoice buyer Eduzz ID.
	InvoiceCustomerEduzzID string `json:"invoiceCustomerEduzzId,omitempty"`
	// InvoiceCustomerDocument is the invoice buyer document.
	InvoiceCustomerDocument string `json:"invoiceCustomerDocument,omitempty"`
	// InvoiceCreatedAt is when the invoice was created.
	InvoiceCreatedAt string `json:"invoiceCreatedAt,omitempty"`
	// InvoicePaidAt is when the invoice was paid.
	InvoicePaidAt string `json:"invoicePaidAt,omitempty"`
	// InvoiceAmount is the exact invoice monetary value without float64.
	InvoiceAmount Decimal `json:"invoiceAmount,omitzero"`
	// CustomFields holds free-form custom registration fields declared as an
	// open JSON object in the OpenAPI specification.
	CustomFields json.RawMessage `json:"customFields,omitempty"`
	// StatusDescription is the human-readable ticket status description.
	StatusDescription string `json:"statusDescription,omitempty"`
	// Tags lists tag IDs attached to the participant.
	Tags []string `json:"tags,omitempty"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

BlinketAttendance is the central Blinket participant type returned by
ListAttendancesByEvent, AddAttendanceManually, and UpdateAttendanceByInviteKey.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the attendance UUID.
- `InviteKey` (`string`) — tag ``json:"inviteKey"``: InviteKey is the public ticket invite key.
- `Name` (`string`) — tag ``json:"name"``: Name is the participant's full name.
- `Email` (`string`) — tag ``json:"email"``: Email is the participant's email address.
- `Document` (`string`) — tag ``json:"document"``: Document is the participant's tax or passport document.
- `DocumentType` (`string`) — tag ``json:"documentType"``: DocumentType is the document type ("cpf" or "passport").
- `Phone` (`string`) — tag ``json:"phone,omitempty"``: Phone is the participant phone (returned by list and update endpoints).
- `PhoneNumber` (`string`) — tag ``json:"phoneNumber,omitempty"``: PhoneNumber is the participant phone (returned by AddAttendanceManually).
- `Status` (`string`) — tag ``json:"status"``: Status is the ticket status ("confirmed", "locked", "presence_confirmed", "paid", "refunded").
- `TicketID` (`string`) — tag ``json:"ticketId,omitempty"``: TicketID is the ticket UUID.
- `TicketName` (`string`) — tag ``json:"ticketName,omitempty"``: TicketName is the ticket category name.
- `CheckinDate` (`string`) — tag ``json:"checkinDate,omitempty"``: CheckinDate is when the participant checked in.
- `ManuallyCreated` (`bool`) — tag ``json:"manuallyCreated"``: ManuallyCreated reports whether the attendance was added manually.
- `FromSqueeze` (`bool`) — tag ``json:"fromSqueeze,omitempty"``: FromSqueeze reports whether the attendance originated from a squeeze page.
- `EduzzID` (`string`) — tag ``json:"eduzzId"``: EduzzID is the participant Eduzz user ID.
- `FirstEduzzID` (`string`) — tag ``json:"firstEduzzId,omitempty"``: FirstEduzzID is the original purchaser Eduzz user ID.
- `InvoiceID` (`string`) — tag ``json:"invoiceId"``: InvoiceID is the linked invoice identifier.
- `EventID` (`string`) — tag ``json:"eventId,omitempty"``: EventID is the parent event UUID.
- `CreatedAt` (`string`) — tag ``json:"createdAt,omitempty"``: CreatedAt is when the attendance was created.
- `ModifiedAt` (`string`) — tag ``json:"modifiedAt"``: ModifiedAt is when the attendance was last modified.
- `InvoiceCustomerName` (`string`) — tag ``json:"invoiceCustomerName,omitempty"``: InvoiceCustomerName is the invoice buyer name.
- `InvoiceCustomerEmail` (`string`) — tag ``json:"invoiceCustomerEmail,omitempty"``: InvoiceCustomerEmail is the invoice buyer email.
- `InvoiceCustomerEduzzID` (`string`) — tag ``json:"invoiceCustomerEduzzId,omitempty"``: InvoiceCustomerEduzzID is the invoice buyer Eduzz ID.
- `InvoiceCustomerDocument` (`string`) — tag ``json:"invoiceCustomerDocument,omitempty"``: InvoiceCustomerDocument is the invoice buyer document.
- `InvoiceCreatedAt` (`string`) — tag ``json:"invoiceCreatedAt,omitempty"``: InvoiceCreatedAt is when the invoice was created.
- `InvoicePaidAt` (`string`) — tag ``json:"invoicePaidAt,omitempty"``: InvoicePaidAt is when the invoice was paid.
- `InvoiceAmount` (`Decimal`) — tag ``json:"invoiceAmount,omitzero"``: InvoiceAmount is the exact invoice monetary value without float64.
- `CustomFields` (`json.RawMessage`) — tag ``json:"customFields,omitempty"``: CustomFields holds free-form custom registration fields declared as an
- `StatusDescription` (`string`) — tag ``json:"statusDescription,omitempty"``: StatusDescription is the human-readable ticket status description.
- `Tags` (`[]string`) — tag ``json:"tags,omitempty"``: Tags lists tag IDs attached to the participant.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API.

**Métodos:**

```go
func (v BlinketAttendance) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [BlinketAttendance] merged with any unknown fields preserved in Extra.

```go
func (v *BlinketAttendance) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [BlinketAttendance] and preserves unknown JSON keys in Extra.

#### `type BlinketAttendanceTag` (struct)

```go
type BlinketAttendanceTag struct {
	// ID is the tag identifier.
	ID string `json:"id"`
	// Title is the tag label.
	Title string `json:"title"`
	// Color is the tag color code.
	Color string `json:"color"`
	// CreatedAt is when the tag was created.
	CreatedAt string `json:"createdAt"`
	// ModifiedAt is when the tag was last modified.
	ModifiedAt string `json:"modifiedAt"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

BlinketAttendanceTag represents a tag applied to event participants.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the tag identifier.
- `Title` (`string`) — tag ``json:"title"``: Title is the tag label.
- `Color` (`string`) — tag ``json:"color"``: Color is the tag color code.
- `CreatedAt` (`string`) — tag ``json:"createdAt"``: CreatedAt is when the tag was created.
- `ModifiedAt` (`string`) — tag ``json:"modifiedAt"``: ModifiedAt is when the tag was last modified.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API.

**Métodos:**

```go
func (v BlinketAttendanceTag) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [BlinketAttendanceTag] merged with any unknown fields preserved in Extra.

```go
func (v *BlinketAttendanceTag) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [BlinketAttendanceTag] and preserves unknown JSON keys in Extra.

#### `type BlinketAttendanceTagInput` (struct)

```go
type BlinketAttendanceTagInput struct {
	// Title is the tag label.
	Title string `json:"title"`
	// Color is the tag color code.
	Color string `json:"color"`
}
```

BlinketAttendanceTagInput is the request payload for creating or updating an
attendance tag.

**Campos:**

- `Title` (`string`) — tag ``json:"title"``: Title is the tag label.
- `Color` (`string`) — tag ``json:"color"``: Color is the tag color code.

#### `type BlinketCheckInInput` (struct)

```go
type BlinketCheckInInput struct {
	// Checkin sets check-in state (true to check in, false to undo).
	Checkin *bool `json:"checkin,omitempty"`
	// Day is the optional event day identifier.
	Day string `json:"day,omitempty"`
	// Attendances lists the invite keys to update.
	Attendances []BlinketCheckInItem `json:"attendances"`
}
```

BlinketCheckInInput is the request payload for
PUT /blinket/v1/attendance-list/check-in.

**Campos:**

- `Checkin` (`*bool`) — tag ``json:"checkin,omitempty"``: Checkin sets check-in state (true to check in, false to undo).
- `Day` (`string`) — tag ``json:"day,omitempty"``: Day is the optional event day identifier.
- `Attendances` (`[]BlinketCheckInItem`) — tag ``json:"attendances"``: Attendances lists the invite keys to update.

#### `type BlinketCheckInItem` (struct)

```go
type BlinketCheckInItem struct {
	// InviteKey is the participant's invite key.
	InviteKey string `json:"inviteKey"`
}
```

BlinketCheckInItem identifies one attendance entry to check in or out.

**Campos:**

- `InviteKey` (`string`) — tag ``json:"inviteKey"``: InviteKey is the participant's invite key.

#### `type BlinketEvent` (struct)

```go
type BlinketEvent struct {
	// ID is the event UUID.
	ID string `json:"id"`
	// UserID is the organizer user UUID.
	UserID string `json:"userId"`
	// Type is the event format ("presential", "online", "live").
	Type string `json:"type"`
	// Title is the event title.
	Title string `json:"title"`
	// Description is the event description.
	Description string `json:"description"`
	// SaleURL is the public ticket sales URL.
	SaleURL string `json:"saleUrl"`
	// StreamURL is the live stream URL, if applicable.
	StreamURL string `json:"streamUrl"`
	// ReserveTime is the checkout reservation duration.
	ReserveTime int `json:"reserveTime"`
	// TransmissionLinks lists streaming links.
	TransmissionLinks []string `json:"transmissionLinks"`
	// IsLive reports whether the event is currently live.
	IsLive bool `json:"isLive"`
	// Files lists attached file URLs.
	Files []string `json:"files"`
	// ActivePrecheckout reports whether pre-checkout is enabled.
	ActivePrecheckout bool `json:"activePrecheckout"`
	// ImageURL is the event cover image URL.
	ImageURL string `json:"imageUrl"`
	// StartAt is when the event starts.
	StartAt string `json:"startAt"`
	// EndAt is when the event ends.
	EndAt string `json:"endAt"`
	// CreatedAt is when the event was created.
	CreatedAt string `json:"createdAt"`
	// ModifiedAt is when the event was last modified.
	ModifiedAt string `json:"modifiedAt"`
	// Tickets lists ticket categories (returned by GetEvent).
	Tickets []BlinketTicket `json:"tickets,omitempty"`
	// Address describes the event venue.
	Address BlinketAddress `json:"address"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

BlinketEvent is the central Blinket event type returned by ListEvents and GetEvent.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the event UUID.
- `UserID` (`string`) — tag ``json:"userId"``: UserID is the organizer user UUID.
- `Type` (`string`) — tag ``json:"type"``: Type is the event format ("presential", "online", "live").
- `Title` (`string`) — tag ``json:"title"``: Title is the event title.
- `Description` (`string`) — tag ``json:"description"``: Description is the event description.
- `SaleURL` (`string`) — tag ``json:"saleUrl"``: SaleURL is the public ticket sales URL.
- `StreamURL` (`string`) — tag ``json:"streamUrl"``: StreamURL is the live stream URL, if applicable.
- `ReserveTime` (`int`) — tag ``json:"reserveTime"``: ReserveTime is the checkout reservation duration.
- `TransmissionLinks` (`[]string`) — tag ``json:"transmissionLinks"``: TransmissionLinks lists streaming links.
- `IsLive` (`bool`) — tag ``json:"isLive"``: IsLive reports whether the event is currently live.
- `Files` (`[]string`) — tag ``json:"files"``: Files lists attached file URLs.
- `ActivePrecheckout` (`bool`) — tag ``json:"activePrecheckout"``: ActivePrecheckout reports whether pre-checkout is enabled.
- `ImageURL` (`string`) — tag ``json:"imageUrl"``: ImageURL is the event cover image URL.
- `StartAt` (`string`) — tag ``json:"startAt"``: StartAt is when the event starts.
- `EndAt` (`string`) — tag ``json:"endAt"``: EndAt is when the event ends.
- `CreatedAt` (`string`) — tag ``json:"createdAt"``: CreatedAt is when the event was created.
- `ModifiedAt` (`string`) — tag ``json:"modifiedAt"``: ModifiedAt is when the event was last modified.
- `Tickets` (`[]BlinketTicket`) — tag ``json:"tickets,omitempty"``: Tickets lists ticket categories (returned by GetEvent).
- `Address` (`BlinketAddress`) — tag ``json:"address"``: Address describes the event venue.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API.

**Métodos:**

```go
func (v BlinketEvent) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [BlinketEvent] merged with any unknown fields preserved in Extra.

```go
func (v *BlinketEvent) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [BlinketEvent] and preserves unknown JSON keys in Extra.

#### `type BlinketGeolocation` (struct)

```go
type BlinketGeolocation struct {
	// Latitude is the geographic latitude.
	Latitude float64 `json:"latitude"`
	// Longitude is the geographic longitude.
	Longitude float64 `json:"longitude"`
}
```

BlinketGeolocation holds geographic coordinates for a [BlinketAddress].

**Campos:**

- `Latitude` (`float64`) — tag ``json:"latitude"``: Latitude is the geographic latitude.
- `Longitude` (`float64`) — tag ``json:"longitude"``: Longitude is the geographic longitude.

#### `type BlinketService` (struct)

```go
type BlinketService struct {
	// client is the owning Eduzz API client.
	client *Client
}
```

BlinketService provides access to Blinket event and attendance endpoints
under /blinket/v1 and /blinket/v2.

**Métodos:**

```go
func (s *BlinketService) AddAttendanceManually(ctx context.Context, in AddBlinketAttendanceInput) (BlinketAttendance, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in AddBlinketAttendanceInput`
- **Retornos:** `BlinketAttendance`, `*Response`, `error`

AddAttendanceManually adds a participant manually to an event
(POST /blinket/v1/attendance-list/add-manually).

This operation sends a ticket invitation email to a person and is never
retried automatically.

```go
func (s *BlinketService) AssignAttendanceTag(ctx context.Context, tagID string, in AssignAttendanceTagInput) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `tagID string`, `in AssignAttendanceTagInput`
- **Retornos:** `*Response`, `error`

AssignAttendanceTag assigns an attendance tag to one or more participants
(POST /blinket/v2/attendance-tags/{id}/attendance-list).

This operation mutates participant tags and is never retried automatically.

```go
func (s *BlinketService) CheckIn(ctx context.Context, in BlinketCheckInInput) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in BlinketCheckInInput`
- **Retornos:** `*Response`, `error`

CheckIn updates check-in status for one or more participants
(PUT /blinket/v1/attendance-list/check-in).

This operation mutates attendance check-in state and is never retried automatically.

```go
func (s *BlinketService) CreateAttendanceTag(ctx context.Context, in BlinketAttendanceTagInput) (BlinketAttendanceTag, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in BlinketAttendanceTagInput`
- **Retornos:** `BlinketAttendanceTag`, `*Response`, `error`

CreateAttendanceTag creates a new attendance tag
(POST /blinket/v1/attendance-tags).

This operation creates a remote resource and is never retried automatically.

```go
func (s *BlinketService) DeleteAttendanceTag(ctx context.Context, id string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `*Response`, `error`

DeleteAttendanceTag permanently deletes an attendance tag and detaches it
from participants (DELETE /blinket/v1/attendance-tags/{id}).

This operation permanently deletes data and is never retried automatically.

```go
func (s *BlinketService) EventsIter(ctx context.Context, opts ListBlinketEventsOptions) iter.Seq2[BlinketEvent, error]
```

- **Parâmetros:** `ctx context.Context`, `opts ListBlinketEventsOptions`
- **Retornos:** `iter.Seq2[BlinketEvent, error]`

EventsIter returns an iterator over all Blinket events matching opts.

```go
func (s *BlinketService) GetEvent(ctx context.Context, id string) (BlinketEvent, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `BlinketEvent`, `*Response`, `error`

GetEvent returns details for a single Blinket event (GET /blinket/v1/events/{id}).

```go
func (s *BlinketService) ListAttendanceTagMembers(ctx context.Context, tagID string) (ItemsEnvelope[string], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `tagID string`
- **Retornos:** `ItemsEnvelope[string]`, `*Response`, `error`

ListAttendanceTagMembers returns participant IDs linked to a tag
(GET /blinket/v1/attendance-tags/{id}/attendance-list).

```go
func (s *BlinketService) ListAttendanceTags(ctx context.Context, opts PageOptions) (Page[BlinketAttendanceTag], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts PageOptions`
- **Retornos:** `Page[BlinketAttendanceTag]`, `*Response`, `error`

ListAttendanceTags lists attendance tags (GET /blinket/v1/attendance-tags).

```go
func (s *BlinketService) ListAttendancesByEvent(ctx context.Context, eventID string, opts ListBlinketAttendancesOptions) (Page[BlinketAttendance], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `eventID string`, `opts ListBlinketAttendancesOptions`
- **Retornos:** `Page[BlinketAttendance]`, `*Response`, `error`

ListAttendancesByEvent lists participants of an event
(GET /blinket/v1/attendance-list/by-event/{id}).

```go
func (s *BlinketService) ListEvents(ctx context.Context, opts ListBlinketEventsOptions) (Page[BlinketEvent], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListBlinketEventsOptions`
- **Retornos:** `Page[BlinketEvent]`, `*Response`, `error`

ListEvents lists Blinket events (GET /blinket/v1/events).

```go
func (s *BlinketService) RemoveAttendanceTagMembers(ctx context.Context, tagID string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `tagID string`
- **Retornos:** `*Response`, `error`

RemoveAttendanceTagMembers detaches a tag from participants
(DELETE /blinket/v1/attendance-tags/{id}/attendance-list).

This operation deletes tag associations and is never retried automatically.

```go
func (s *BlinketService) ResendTicketEmail(ctx context.Context, in ResendTicketEmailInput) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ResendTicketEmailInput`
- **Retornos:** `*Response`, `error`

ResendTicketEmail resends the event ticket email to a participant
(POST /blinket/v1/attendance-list/resend-ticket-email).

This operation sends an email to a person and is never retried automatically.

```go
func (s *BlinketService) UpdateAttendanceByInviteKey(ctx context.Context, inviteKey string, in UpdateBlinketAttendanceInput) (BlinketAttendance, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `inviteKey string`, `in UpdateBlinketAttendanceInput`
- **Retornos:** `BlinketAttendance`, `*Response`, `error`

UpdateAttendanceByInviteKey transfers or updates ticket holder details
(PUT /blinket/v1/attendance-list/update-by-invitekey/{id}).

This operation mutates ticket ownership and is never retried automatically.

```go
func (s *BlinketService) UpdateAttendanceTag(ctx context.Context, id string, in BlinketAttendanceTagInput) (BlinketAttendanceTag, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `in BlinketAttendanceTagInput`
- **Retornos:** `BlinketAttendanceTag`, `*Response`, `error`

UpdateAttendanceTag updates an existing attendance tag
(PUT /blinket/v1/attendance-tags/{id}).

This operation mutates remote state and is never retried automatically.

#### `type BlinketTicket` (struct)

```go
type BlinketTicket struct {
	// ID is the ticket UUID.
	ID string `json:"id"`
	// EventID is the parent event UUID.
	EventID string `json:"eventId"`
	// Name is the ticket category name.
	Name string `json:"name"`
	// IsPaid reports whether the ticket is paid.
	IsPaid bool `json:"isPaid"`
	// ShowOnPage reports whether the ticket is visible on the event page.
	ShowOnPage bool `json:"showOnPage"`
	// BuyLimit reports whether a purchase limit is enforced.
	BuyLimit bool `json:"buyLimit"`
	// BuyMinimum is the minimum purchase quantity.
	BuyMinimum int `json:"buyMinimum"`
	// IsUnlimited reports whether ticket stock is unlimited.
	IsUnlimited bool `json:"isUnlimited"`
	// IsActive reports whether the ticket is active.
	IsActive bool `json:"isActive"`
	// CreatedAt is when the ticket was created.
	CreatedAt string `json:"createdAt"`
	// ModifiedAt is when the ticket was last modified.
	ModifiedAt string `json:"modifiedAt"`
	// Lots lists the pricing lots for this ticket.
	Lots []BlinketTicketLot `json:"lots"`
}
```

BlinketTicket describes a ticket category on a [BlinketEvent].

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the ticket UUID.
- `EventID` (`string`) — tag ``json:"eventId"``: EventID is the parent event UUID.
- `Name` (`string`) — tag ``json:"name"``: Name is the ticket category name.
- `IsPaid` (`bool`) — tag ``json:"isPaid"``: IsPaid reports whether the ticket is paid.
- `ShowOnPage` (`bool`) — tag ``json:"showOnPage"``: ShowOnPage reports whether the ticket is visible on the event page.
- `BuyLimit` (`bool`) — tag ``json:"buyLimit"``: BuyLimit reports whether a purchase limit is enforced.
- `BuyMinimum` (`int`) — tag ``json:"buyMinimum"``: BuyMinimum is the minimum purchase quantity.
- `IsUnlimited` (`bool`) — tag ``json:"isUnlimited"``: IsUnlimited reports whether ticket stock is unlimited.
- `IsActive` (`bool`) — tag ``json:"isActive"``: IsActive reports whether the ticket is active.
- `CreatedAt` (`string`) — tag ``json:"createdAt"``: CreatedAt is when the ticket was created.
- `ModifiedAt` (`string`) — tag ``json:"modifiedAt"``: ModifiedAt is when the ticket was last modified.
- `Lots` (`[]BlinketTicketLot`) — tag ``json:"lots"``: Lots lists the pricing lots for this ticket.

#### `type BlinketTicketLot` (struct)

```go
type BlinketTicketLot struct {
	// ID is the lot UUID.
	ID string `json:"id"`
	// TicketID is the parent ticket UUID.
	TicketID string `json:"ticketId"`
	// Name is the lot display name.
	Name string `json:"name"`
	// Quantity is the number of tickets in this lot.
	Quantity int `json:"quantity"`
	// Value is the exact monetary ticket price without float64.
	Value Decimal `json:"value"`
	// IsActive reports whether the lot is active.
	IsActive bool `json:"isActive"`
	// StartSaleAt is when lot sales begin.
	StartSaleAt string `json:"startSaleAt"`
	// EndSaleAt is when lot sales end.
	EndSaleAt string `json:"endSaleAt"`
	// CreatedAt is when the lot was created.
	CreatedAt string `json:"createdAt"`
	// ModifiedAt is when the lot was last modified.
	ModifiedAt string `json:"modifiedAt"`
	// EduzzProductID is the linked Eduzz product ID.
	EduzzProductID int64 `json:"eduzzProductId"`
}
```

BlinketTicketLot describes a pricing lot for a [BlinketTicket].

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the lot UUID.
- `TicketID` (`string`) — tag ``json:"ticketId"``: TicketID is the parent ticket UUID.
- `Name` (`string`) — tag ``json:"name"``: Name is the lot display name.
- `Quantity` (`int`) — tag ``json:"quantity"``: Quantity is the number of tickets in this lot.
- `Value` (`Decimal`) — tag ``json:"value"``: Value is the exact monetary ticket price without float64.
- `IsActive` (`bool`) — tag ``json:"isActive"``: IsActive reports whether the lot is active.
- `StartSaleAt` (`string`) — tag ``json:"startSaleAt"``: StartSaleAt is when lot sales begin.
- `EndSaleAt` (`string`) — tag ``json:"endSaleAt"``: EndSaleAt is when lot sales end.
- `CreatedAt` (`string`) — tag ``json:"createdAt"``: CreatedAt is when the lot was created.
- `ModifiedAt` (`string`) — tag ``json:"modifiedAt"``: ModifiedAt is when the lot was last modified.
- `EduzzProductID` (`int64`) — tag ``json:"eduzzProductId"``: EduzzProductID is the linked Eduzz product ID.

#### `type BulkCancelItemResult` (struct)

```go
type BulkCancelItemResult struct {
	// SubscriptionID is the subscription identifier.
	SubscriptionID string `json:"subscriptionId"`
	// Status is the per-item status ("accepted", "canceled", "failed", etc.).
	Status string `json:"status"`
	// Error holds an item-level error message when the item failed, if any.
	Error string `json:"error,omitempty"`
}
```

BulkCancelItemResult describes the per-item outcome for a subscription
submitted to [MyEduzzService.BulkCancelSubscriptions].

**Campos:**

- `SubscriptionID` (`string`) — tag ``json:"subscriptionId"``: SubscriptionID is the subscription identifier.
- `Status` (`string`) — tag ``json:"status"``: Status is the per-item status ("accepted", "canceled", "failed", etc.).
- `Error` (`string`) — tag ``json:"error,omitempty"``: Error holds an item-level error message when the item failed, if any.

#### `type BulkCancelResult` (struct)

```go
type BulkCancelResult struct {
	// Message is the status message returned by Eduzz.
	Message string `json:"message"`
	// Results holds per-subscription outcomes when explicitly returned by the server.
	Results []BulkCancelItemResult `json:"results,omitempty"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

BulkCancelResult is the response returned by
[MyEduzzService.BulkCancelSubscriptions]. Eduzz processes bulk cancellation
asynchronously (HTTP 202 with a status message); Results is populated only
when the server explicitly returns per-item outcomes and remains empty
otherwise. Confirm individual cancellations by calling
[MyEduzzService.GetSubscription] for each subscription ID.

**Campos:**

- `Message` (`string`) — tag ``json:"message"``: Message is the status message returned by Eduzz.
- `Results` (`[]BulkCancelItemResult`) — tag ``json:"results,omitempty"``: Results holds per-subscription outcomes when explicitly returned by the server.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API.

**Métodos:**

```go
func (v BulkCancelResult) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [BulkCancelResult] merged with any unknown fields preserved in Extra.

```go
func (v *BulkCancelResult) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [BulkCancelResult] and preserves unknown JSON keys in Extra.

#### `type BulkCancelSubscriptionsInput` (struct)

```go
type BulkCancelSubscriptionsInput struct {
	// Subscriptions lists the subscription contract IDs to cancel.
	Subscriptions []string `json:"subscriptions"`
	// CancelReason is an optional cancellation reason.
	CancelReason string `json:"cancelReason,omitempty"`
}
```

BulkCancelSubscriptionsInput is the request payload for
POST /myeduzz/v1/subscriptions/bulk-cancel.

**Campos:**

- `Subscriptions` (`[]string`) — tag ``json:"subscriptions"``: Subscriptions lists the subscription contract IDs to cancel.
- `CancelReason` (`string`) — tag ``json:"cancelReason,omitempty"``: CancelReason is an optional cancellation reason.

#### `type CampaignClickResult` (struct)

```go
type CampaignClickResult struct {
	// Affiliate is the affiliate click conversion count.
	Affiliate int `json:"affiliate"`
	// Producer is the producer click conversion count.
	Producer int `json:"producer"`
}
```

CampaignClickResult holds click metrics for a [ProductCampaign].

**Campos:**

- `Affiliate` (`int`) — tag ``json:"affiliate"``: Affiliate is the affiliate click conversion count.
- `Producer` (`int`) — tag ``json:"producer"``: Producer is the producer click conversion count.

#### `type ChangeFiscalDocumentStatusInput` (struct)

```go
type ChangeFiscalDocumentStatusInput struct {
	// Status is the new fiscal document status.
	Status FiscalDocumentStatus `json:"status"`
}
```

ChangeFiscalDocumentStatusInput is the request payload for changing a fiscal
document status.

**Campos:**

- `Status` (`FiscalDocumentStatus`) — tag ``json:"status"``: Status is the new fiscal document status.

#### `type ChangeRecurringDateInput` (struct)

```go
type ChangeRecurringDateInput struct {
	// DueDateDay is the new recurring billing day ("1", "5", "10", "15", "20", or "25").
	DueDateDay string `json:"dueDateDay"`
	// Motive is the documented reason for changing the billing day.
	Motive string `json:"motive"`
}
```

ChangeRecurringDateInput is the request payload for
PUT /myeduzz/v1/subscriptions/{id}/recurring-date.

**Campos:**

- `DueDateDay` (`string`) — tag ``json:"dueDateDay"``: DueDateDay is the new recurring billing day ("1", "5", "10", "15", "20", or "25").
- `Motive` (`string`) — tag ``json:"motive"``: Motive is the documented reason for changing the billing day.

#### `type ChargebackDetail` (struct)

```go
type ChargebackDetail struct {
	// RequestedAt is when the chargeback was opened.
	RequestedAt string `json:"requestedAt"`
	// LimitDate is the deadline to submit dispute documents.
	LimitDate string `json:"limitDate,omitempty"`
	// DocumentsUploadedAt is when dispute documents were uploaded.
	DocumentsUploadedAt string `json:"documentsUploadedAt,omitempty"`
	// Status is the current chargeback status.
	Status ChargebackStatus `json:"status"`
}
```

ChargebackDetail holds chargeback timestamps and status on a [ChargebackItem].

**Campos:**

- `RequestedAt` (`string`) — tag ``json:"requestedAt"``: RequestedAt is when the chargeback was opened.
- `LimitDate` (`string`) — tag ``json:"limitDate,omitempty"``: LimitDate is the deadline to submit dispute documents.
- `DocumentsUploadedAt` (`string`) — tag ``json:"documentsUploadedAt,omitempty"``: DocumentsUploadedAt is when dispute documents were uploaded.
- `Status` (`ChargebackStatus`) — tag ``json:"status"``: Status is the current chargeback status.

#### `type ChargebackItem` (struct)

```go
type ChargebackItem struct {
	// ID is the sale identifier associated with the chargeback.
	ID string `json:"id"`
	// Total is the disputed sale total.
	Total Money `json:"total"`
	// Chargeback holds dispute lifecycle metadata.
	Chargeback ChargebackDetail `json:"chargeback"`
	// Affiliate is the optional affiliate reference.
	Affiliate *SalePartyRef `json:"affiliate,omitzero"`
	// Product describes the disputed product.
	Product SaleProduct `json:"product"`
	// Buyer describes the buyer who initiated the chargeback.
	Buyer SalePerson `json:"buyer"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ChargebackItem represents one chargeback returned by
GET /myeduzz/v1/sales/chargebacks.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the sale identifier associated with the chargeback.
- `Total` (`Money`) — tag ``json:"total"``: Total is the disputed sale total.
- `Chargeback` (`ChargebackDetail`) — tag ``json:"chargeback"``: Chargeback holds dispute lifecycle metadata.
- `Affiliate` (`*SalePartyRef`) — tag ``json:"affiliate,omitzero"``: Affiliate is the optional affiliate reference.
- `Product` (`SaleProduct`) — tag ``json:"product"``: Product describes the disputed product.
- `Buyer` (`SalePerson`) — tag ``json:"buyer"``: Buyer describes the buyer who initiated the chargeback.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API.

**Métodos:**

```go
func (v ChargebackItem) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [ChargebackItem] merged with any unknown fields preserved in Extra.

```go
func (v *ChargebackItem) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [ChargebackItem] and preserves unknown JSON keys in Extra.

#### `type ChargebackStatus` (named)

```go
type ChargebackStatus string
```

ChargebackStatus identifies the status of a sale chargeback.

#### `type Client` (struct)

```go
type Client struct {
	// Accounts provides authenticated account operations (/accounts/v1).
	Accounts *AccountsService
	// MyEduzz provides sales, subscriptions, products, customers, affiliates,
	// and financial operations (/myeduzz/v1 and /myeduzz/v2).
	MyEduzz *MyEduzzService
	// Webhooks provides webhook subscription, origin, and secret management
	// (/webhook/v1).
	Webhooks *WebhooksService
	// Sun provides Checkout Sun cart operations (/sun/v1).
	Sun *SunService
	// Nutror provides Nutror member-area operations (/nutror/v1).
	Nutror *NutrorService
	// Alpaclass provides Alpaclass school and student operations (/alpaclass/v1).
	Alpaclass *AlpaclassService
	// Blinket provides Blinket event and attendance operations (/blinket/v1 and /blinket/v2).
	Blinket *BlinketService
	// HeyCamp provides HeyCamp community operations (/heycamp/v1).
	HeyCamp *HeyCampService
	// SafeVideo provides SafeVideo media operations (/safevideo/v1).
	SafeVideo *SafeVideoService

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

Client is a safe-for-concurrent-use HTTP client for the Eduzz Public API.

**Campos:**

- `Accounts` (`*AccountsService`): Accounts provides authenticated account operations (/accounts/v1).
- `MyEduzz` (`*MyEduzzService`): MyEduzz provides sales, subscriptions, products, customers, affiliates,
- `Webhooks` (`*WebhooksService`): Webhooks provides webhook subscription, origin, and secret management
- `Sun` (`*SunService`): Sun provides Checkout Sun cart operations (/sun/v1).
- `Nutror` (`*NutrorService`): Nutror provides Nutror member-area operations (/nutror/v1).
- `Alpaclass` (`*AlpaclassService`): Alpaclass provides Alpaclass school and student operations (/alpaclass/v1).
- `Blinket` (`*BlinketService`): Blinket provides Blinket event and attendance operations (/blinket/v1 and /blinket/v2).
- `HeyCamp` (`*HeyCampService`): HeyCamp provides HeyCamp community operations (/heycamp/v1).
- `SafeVideo` (`*SafeVideoService`): SafeVideo provides SafeVideo media operations (/safevideo/v1).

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

NewClientFromEnv constructs a [Client] configured from EDUZZ_ACCESS_TOKEN,
EDUZZ_BASE_URL, and EDUZZ_TIMEOUT. Explicit [Option] values passed in opts
take precedence over environment variables. It returns
[ErrMissingCredentials] if no authentication is configured by either the
environment or opts.

#### `type ClientCredentialsConfig` (struct)

```go
type ClientCredentialsConfig struct {
	// TokenURL is the OAuth 2.0 token endpoint URL. Defaults to
	// [DefaultTokenURL] when empty. Must use HTTPS, or HTTP only on loopback
	// addresses, with no userinfo, query, or fragment.
	TokenURL string
	// ClientID is the OAuth 2.0 client identifier from console.eduzz.com.
	ClientID string
	// ClientSecret is the OAuth 2.0 client secret wrapped in [Secret].
	ClientSecret Secret
	// Scopes is an optional list of OAuth 2.0 scopes to request.
	Scopes []string
	// Store is an optional shared [TokenStore] used to coordinate the single
	// active token allowed per Eduzz application across multiple servers. After
	// an HTTP 401, the client re-reads Store before minting a new token.
	Store TokenStore
	// HTTPClient is an optional HTTP client used for token requests. It is
	// copied before use and never mutated.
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

ClientCredentialsConfig configures an OAuth 2.0 client credentials
[TokenSource] created by [ClientCredentials].

**Campos:**

- `TokenURL` (`string`): TokenURL is the OAuth 2.0 token endpoint URL. Defaults to
- `ClientID` (`string`): ClientID is the OAuth 2.0 client identifier from console.eduzz.com.
- `ClientSecret` (`Secret`): ClientSecret is the OAuth 2.0 client secret wrapped in [Secret].
- `Scopes` (`[]string`): Scopes is an optional list of OAuth 2.0 scopes to request.
- `Store` (`TokenStore`): Store is an optional shared [TokenStore] used to coordinate the single
- `HTTPClient` (`*http.Client`): HTTPClient is an optional HTTP client used for token requests. It is
- `Timeout` (`time.Duration`): Timeout is the maximum duration for each token endpoint request. Defaults
- `ExpirySkew` (`time.Duration`): ExpirySkew is how early before expiry a cached token is refreshed.
- `MaxResponseBytes` (`int64`): MaxResponseBytes caps the token response body size. Defaults to 1 MiB when
- `Now` (`func() time.Time`): Now returns the current time. Defaults to [time.Now] when nil.

#### `type CouponProduct` (struct)

```go
type CouponProduct struct {
	// ID is the product identifier.
	ID string `json:"id"`
	// Title is the product title.
	Title string `json:"title"`
	// Price is the original product price.
	Price Money `json:"price"`
	// PriceWithDiscount is the discounted product price.
	PriceWithDiscount Money `json:"priceWithDiscount"`
	// Link is the discounted checkout link.
	Link string `json:"link"`
}
```

CouponProduct describes a product eligible for a [ProductCoupon].

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the product identifier.
- `Title` (`string`) — tag ``json:"title"``: Title is the product title.
- `Price` (`Money`) — tag ``json:"price"``: Price is the original product price.
- `PriceWithDiscount` (`Money`) — tag ``json:"priceWithDiscount"``: PriceWithDiscount is the discounted product price.
- `Link` (`string`) — tag ``json:"link"``: Link is the discounted checkout link.

#### `type CreateAlpaclassStudentInput` (struct)

```go
type CreateAlpaclassStudentInput struct {
	// Name is the student's full name.
	Name string `json:"name"`
	// Email is the student's email address.
	Email string `json:"email"`
	// Phone is the student's phone number.
	Phone string `json:"phone"`
	// Document is the student's tax document.
	Document string `json:"document"`
	// Tags lists tags assigned to the student.
	Tags []string `json:"tags"`
}
```

CreateAlpaclassStudentInput is the request payload for
POST /alpaclass/v1/producer/teams/{teamId}/students.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the student's full name.
- `Email` (`string`) — tag ``json:"email"``: Email is the student's email address.
- `Phone` (`string`) — tag ``json:"phone"``: Phone is the student's phone number.
- `Document` (`string`) — tag ``json:"document"``: Document is the student's tax document.
- `Tags` (`[]string`) — tag ``json:"tags"``: Tags lists tags assigned to the student.

#### `type CreateHeyCampInvitationInput` (struct)

```go
type CreateHeyCampInvitationInput struct {
	// CommunityID is the target community identifier.
	CommunityID int64 `json:"communityId"`
	// SpaceID is the target space identifier.
	SpaceID int64 `json:"spaceId"`
	// Email is the invitee's email address.
	Email string `json:"email"`
}
```

CreateHeyCampInvitationInput is the request payload for
POST /heycamp/v1/invitations.

**Campos:**

- `CommunityID` (`int64`) — tag ``json:"communityId"``: CommunityID is the target community identifier.
- `SpaceID` (`int64`) — tag ``json:"spaceId"``: SpaceID is the target space identifier.
- `Email` (`string`) — tag ``json:"email"``: Email is the invitee's email address.

#### `type CreateNutrorAnswerInput` (struct)

```go
type CreateNutrorAnswerInput struct {
	// Text is the answer body text.
	Text string `json:"text"`
}
```

CreateNutrorAnswerInput is the request payload for
POST /nutror/v1/comments/{id}/answers.

**Campos:**

- `Text` (`string`) — tag ``json:"text"``: Text is the answer body text.

#### `type CreateSunCartInput` (struct)

```go
type CreateSunCartInput struct {
	// OrderID is the caller-supplied external order identifier.
	OrderID string `json:"orderId"`
	// PostbackURL is the callback URL notified on payment events.
	PostbackURL string `json:"postbackUrl"`
	// ReturnURL is the browser redirect URL after checkout.
	ReturnURL string `json:"returnUrl"`
	// Installments is the maximum number of installments allowed.
	Installments int `json:"installments"`
	// ShippingValue is the exact shipping cost without float64.
	ShippingValue Decimal `json:"shippingValue"`
	// Items lists the products consolidated into the cart.
	Items []SunCartItem `json:"items"`
	// Customer holds pre-filled buyer data.
	Customer SunCartCustomer `json:"customer"`
}
```

CreateSunCartInput is the request payload for POST /sun/v1/cart.

**Campos:**

- `OrderID` (`string`) — tag ``json:"orderId"``: OrderID is the caller-supplied external order identifier.
- `PostbackURL` (`string`) — tag ``json:"postbackUrl"``: PostbackURL is the callback URL notified on payment events.
- `ReturnURL` (`string`) — tag ``json:"returnUrl"``: ReturnURL is the browser redirect URL after checkout.
- `Installments` (`int`) — tag ``json:"installments"``: Installments is the maximum number of installments allowed.
- `ShippingValue` (`Decimal`) — tag ``json:"shippingValue"``: ShippingValue is the exact shipping cost without float64.
- `Items` (`[]SunCartItem`) — tag ``json:"items"``: Items lists the products consolidated into the cart.
- `Customer` (`SunCartCustomer`) — tag ``json:"customer"``: Customer holds pre-filled buyer data.

#### `type Customer` (struct)

```go
type Customer struct {
	// ID is the customer identifier.
	ID string `json:"id"`
	// Name is the customer's full name.
	Name string `json:"name"`
	// Email is the customer's email address.
	Email string `json:"email"`
	// Phone is the customer's structured phone number.
	Phone MyEduzzPhone `json:"phone"`
	// Address holds the customer's address (returned by GetCustomerByEmail).
	Address *CustomerAddress `json:"address,omitzero"`
	// PurchaseHistoryOverview holds purchase summary totals (returned by ListCustomers).
	PurchaseHistoryOverview *CustomerPurchaseHistory `json:"purchaseHistoryOverview,omitzero"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Customer is the central MyEduzz buyer type returned by ListCustomers and
GetCustomerByEmail.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the customer identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the customer's full name.
- `Email` (`string`) — tag ``json:"email"``: Email is the customer's email address.
- `Phone` (`MyEduzzPhone`) — tag ``json:"phone"``: Phone is the customer's structured phone number.
- `Address` (`*CustomerAddress`) — tag ``json:"address,omitzero"``: Address holds the customer's address (returned by GetCustomerByEmail).
- `PurchaseHistoryOverview` (`*CustomerPurchaseHistory`) — tag ``json:"purchaseHistoryOverview,omitzero"``: PurchaseHistoryOverview holds purchase summary totals (returned by ListCustomers).
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API.

**Métodos:**

```go
func (v Customer) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [Customer] merged with any unknown fields preserved in Extra.

```go
func (v *Customer) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [Customer] and preserves unknown JSON keys in Extra.

#### `type CustomerAddress` (struct)

```go
type CustomerAddress struct {
	// Street is the street name.
	Street string `json:"street,omitempty"`
	// Number is the street number.
	Number string `json:"number,omitempty"`
	// Supplement is the address complement.
	Supplement string `json:"supplement,omitempty"`
	// CEP is the postal code.
	CEP string `json:"cep,omitempty"`
	// State is the state code.
	State string `json:"state,omitempty"`
	// Country is the country name or code.
	Country string `json:"country,omitempty"`
}
```

CustomerAddress represents a buyer's address returned by
GET /myeduzz/v1/customers/{email}.

**Campos:**

- `Street` (`string`) — tag ``json:"street,omitempty"``: Street is the street name.
- `Number` (`string`) — tag ``json:"number,omitempty"``: Number is the street number.
- `Supplement` (`string`) — tag ``json:"supplement,omitempty"``: Supplement is the address complement.
- `CEP` (`string`) — tag ``json:"cep,omitempty"``: CEP is the postal code.
- `State` (`string`) — tag ``json:"state,omitempty"``: State is the state code.
- `Country` (`string`) — tag ``json:"country,omitempty"``: Country is the country name or code.

#### `type CustomerPurchaseHistory` (struct)

```go
type CustomerPurchaseHistory struct {
	// ProductsQuantity is the count of purchased products.
	ProductsQuantity int `json:"productsQuantity"`
	// Net is the total net purchase value.
	Net Money `json:"net"`
	// Gross is the total gross purchase value.
	Gross Money `json:"gross"`
}
```

CustomerPurchaseHistory summarizes a buyer's purchase totals in ListCustomers.

**Campos:**

- `ProductsQuantity` (`int`) — tag ``json:"productsQuantity"``: ProductsQuantity is the count of purchased products.
- `Net` (`Money`) — tag ``json:"net"``: Net is the total net purchase value.
- `Gross` (`Money`) — tag ``json:"gross"``: Gross is the total gross purchase value.

#### `type Decimal` (named)

```go
type Decimal string
```

Decimal represents an exact base-10 decimal number without floating-point
rounding error. It accepts JSON numbers, JSON numeric strings, and JSON null
when unmarshaling, and marshals as a JSON number.

**Construtores:**

```go
func NewDecimal(s string) (Decimal, error)
```

- **Parâmetros:** `s string`
- **Retornos:** `Decimal`, `error`

NewDecimal validates and returns s as a [Decimal]. Valid values match an
optional leading minus sign, one or more ASCII digits, and an optional
fractional part separated by a single dot.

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

MarshalJSON encodes d as a JSON number. An empty [Decimal] encodes as 0.

```go
func (d Decimal) String() string
```

- **Retornos:** `string`

String returns the canonical string representation of d.

```go
func (d *Decimal) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a JSON number, numeric string, or null into d.

#### `type ErrorItem` (struct)

```go
type ErrorItem struct {
	// Code is the machine-readable error code for this item, if provided.
	Code string
	// Description is the human-readable description for this item, if provided.
	Description string
	// Field is the input field associated with this error, if provided.
	Field string
	// Data holds optional structured metadata returned alongside the error item.
	Data json.RawMessage
}
```

ErrorItem represents a single error entry returned in a multi-error API
response payload.

**Campos:**

- `Code` (`string`): Code is the machine-readable error code for this item, if provided.
- `Description` (`string`): Description is the human-readable description for this item, if provided.
- `Field` (`string`): Field is the input field associated with this error, if provided.
- `Data` (`json.RawMessage`): Data holds optional structured metadata returned alongside the error item.

#### `type ExchangeCodeConfig` (struct)

```go
type ExchangeCodeConfig struct {
	// TokenURL overrides [DefaultTokenURL] when non-empty.
	TokenURL string
	// ClientID is the OAuth 2.0 client identifier.
	ClientID string
	// ClientSecret is the OAuth 2.0 client secret wrapped in [Secret].
	ClientSecret Secret
	// Code is the authorization code received at the redirect callback wrapped
	// in [Secret].
	Code Secret
	// RedirectURI is the callback URI (sent as "redirect_uri" in the token
	// request JSON body per the Eduzz parameter table).
	RedirectURI string
	// HTTPClient is an optional HTTP client used for the token exchange. It is
	// copied before use and never mutated.
	HTTPClient *http.Client
	// Timeout bounds the token exchange HTTP call. Defaults to 30 seconds.
	Timeout time.Duration
	// MaxResponseBytes caps the token response body size. Defaults to 1 MiB.
	MaxResponseBytes int64
	// Now supplies the current time. Defaults to [time.Now].
	Now func() time.Time
}
```

ExchangeCodeConfig configures an OAuth 2.0 authorization_code token exchange
performed by [ExchangeCode].

**Campos:**

- `TokenURL` (`string`): TokenURL overrides [DefaultTokenURL] when non-empty.
- `ClientID` (`string`): ClientID is the OAuth 2.0 client identifier.
- `ClientSecret` (`Secret`): ClientSecret is the OAuth 2.0 client secret wrapped in [Secret].
- `Code` (`Secret`): Code is the authorization code received at the redirect callback wrapped
- `RedirectURI` (`string`): RedirectURI is the callback URI (sent as "redirect_uri" in the token
- `HTTPClient` (`*http.Client`): HTTPClient is an optional HTTP client used for the token exchange. It is
- `Timeout` (`time.Duration`): Timeout bounds the token exchange HTTP call. Defaults to 30 seconds.
- `MaxResponseBytes` (`int64`): MaxResponseBytes caps the token response body size. Defaults to 1 MiB.
- `Now` (`func() time.Time`): Now supplies the current time. Defaults to [time.Now].

#### `type ExtendEnrollmentAccessInput` (struct)

```go
type ExtendEnrollmentAccessInput struct {
	// ExpiredAt is the new expiration timestamp in UTC RFC 3339 format (use [FormatUTC]).
	ExpiredAt string `json:"expiredAt"`
}
```

ExtendEnrollmentAccessInput is the request payload for
PUT /nutror/v1/enrollments/{id}/extend-access.

**Campos:**

- `ExpiredAt` (`string`) — tag ``json:"expiredAt"``: ExpiredAt is the new expiration timestamp in UTC RFC 3339 format (use [FormatUTC]).

#### `type FinancialStatementEntry` (struct)

```go
type FinancialStatementEntry struct {
	// ID is the statement entry identifier.
	ID string `json:"id"`
	// CreditDate is the timestamp when funds are credited.
	CreditDate string `json:"creditDate"`
	// Description describes the financial movement.
	Description string `json:"description"`
	// SaleID is the associated sale identifier, if any.
	SaleID string `json:"saleId"`
	// Type is the movement category (sale, refund, bonus, fee, etc.).
	Type string `json:"type"`
	// Value is the exact monetary amount.
	Value Money `json:"value"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

FinancialStatementEntry represents one entry returned by
GET /myeduzz/v2/financial/statement.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the statement entry identifier.
- `CreditDate` (`string`) — tag ``json:"creditDate"``: CreditDate is the timestamp when funds are credited.
- `Description` (`string`) — tag ``json:"description"``: Description describes the financial movement.
- `SaleID` (`string`) — tag ``json:"saleId"``: SaleID is the associated sale identifier, if any.
- `Type` (`string`) — tag ``json:"type"``: Type is the movement category (sale, refund, bonus, fee, etc.).
- `Value` (`Money`) — tag ``json:"value"``: Value is the exact monetary amount.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API.

**Métodos:**

```go
func (v FinancialStatementEntry) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [FinancialStatementEntry] merged with any unknown fields preserved in Extra.

```go
func (v *FinancialStatementEntry) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [FinancialStatementEntry] and preserves unknown JSON keys in Extra.

#### `type FiscalAddress` (struct)

```go
type FiscalAddress struct {
	// Street is the street name.
	Street string `json:"street,omitempty"`
	// Number is the street number.
	Number string `json:"number,omitempty"`
	// Complement is the address complement.
	Complement string `json:"complement,omitempty"`
	// District is the district (used by source and destination).
	District string `json:"district,omitempty"`
	// Neighborhood is the neighborhood (used by client).
	Neighborhood string `json:"neighborhood,omitempty"`
	// ZipCode is the postal code.
	ZipCode string `json:"zipCode,omitempty"`
	// CountryForeign is the foreign country name, if applicable.
	CountryForeign string `json:"countryForeign,omitempty"`
	// City is the city name.
	City string `json:"city,omitempty"`
	// UF is the Brazilian state code (used by source and destination).
	UF string `json:"uf,omitempty"`
	// State is the state code or name (used by client).
	State string `json:"state,omitempty"`
	// Country is the country name or code.
	Country string `json:"country,omitempty"`
}
```

FiscalAddress represents an address on a fiscal source, destination, or client.

**Campos:**

- `Street` (`string`) — tag ``json:"street,omitempty"``: Street is the street name.
- `Number` (`string`) — tag ``json:"number,omitempty"``: Number is the street number.
- `Complement` (`string`) — tag ``json:"complement,omitempty"``: Complement is the address complement.
- `District` (`string`) — tag ``json:"district,omitempty"``: District is the district (used by source and destination).
- `Neighborhood` (`string`) — tag ``json:"neighborhood,omitempty"``: Neighborhood is the neighborhood (used by client).
- `ZipCode` (`string`) — tag ``json:"zipCode,omitempty"``: ZipCode is the postal code.
- `CountryForeign` (`string`) — tag ``json:"countryForeign,omitempty"``: CountryForeign is the foreign country name, if applicable.
- `City` (`string`) — tag ``json:"city,omitempty"``: City is the city name.
- `UF` (`string`) — tag ``json:"uf,omitempty"``: UF is the Brazilian state code (used by source and destination).
- `State` (`string`) — tag ``json:"state,omitempty"``: State is the state code or name (used by client).
- `Country` (`string`) — tag ``json:"country,omitempty"``: Country is the country name or code.

#### `type FiscalClient` (struct)

```go
type FiscalClient struct {
	// ID is the client identifier.
	ID string `json:"id"`
	// Name is the client name.
	Name string `json:"name"`
	// Document is the client tax document.
	Document string `json:"document"`
	// Email is the client email.
	Email string `json:"email"`
	// Tel is the landline phone (used on affiliate fiscal documents).
	Tel string `json:"tel,omitempty"`
	// Tel2 is the secondary landline phone (used on affiliate fiscal documents).
	Tel2 string `json:"tel2,omitempty"`
	// Cell is the mobile phone (used on affiliate fiscal documents).
	Cell string `json:"cell,omitempty"`
	// Telephone is the landline phone (used on buyer fiscal documents).
	Telephone string `json:"telephone,omitempty"`
	// Telephone2 is the secondary landline phone (used on buyer fiscal documents).
	Telephone2 string `json:"telephone2,omitempty"`
	// Cellphone is the mobile phone (used on buyer fiscal documents).
	Cellphone string `json:"cellphone,omitempty"`
	// Address is the client address.
	Address FiscalAddress `json:"address"`
}
```

FiscalClient describes the buyer/client linked to a fiscal document.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the client identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the client name.
- `Document` (`string`) — tag ``json:"document"``: Document is the client tax document.
- `Email` (`string`) — tag ``json:"email"``: Email is the client email.
- `Tel` (`string`) — tag ``json:"tel,omitempty"``: Tel is the landline phone (used on affiliate fiscal documents).
- `Tel2` (`string`) — tag ``json:"tel2,omitempty"``: Tel2 is the secondary landline phone (used on affiliate fiscal documents).
- `Cell` (`string`) — tag ``json:"cell,omitempty"``: Cell is the mobile phone (used on affiliate fiscal documents).
- `Telephone` (`string`) — tag ``json:"telephone,omitempty"``: Telephone is the landline phone (used on buyer fiscal documents).
- `Telephone2` (`string`) — tag ``json:"telephone2,omitempty"``: Telephone2 is the secondary landline phone (used on buyer fiscal documents).
- `Cellphone` (`string`) — tag ``json:"cellphone,omitempty"``: Cellphone is the mobile phone (used on buyer fiscal documents).
- `Address` (`FiscalAddress`) — tag ``json:"address"``: Address is the client address.

#### `type FiscalCodeDescription` (struct)

```go
type FiscalCodeDescription struct {
	// Code is the fiscal code.
	Code string `json:"code"`
	// Description is the human-readable description.
	Description string `json:"description"`
}
```

FiscalCodeDescription holds a tax code and its description.

**Campos:**

- `Code` (`string`) — tag ``json:"code"``: Code is the fiscal code.
- `Description` (`string`) — tag ``json:"description"``: Description is the human-readable description.

#### `type FiscalDestination` (struct)

```go
type FiscalDestination struct {
	// CompanyName is the recipient company name.
	CompanyName string `json:"companyName"`
	// TaxType is the tax regime type.
	TaxType string `json:"taxType"`
	// TaxID is the recipient tax identifier.
	TaxID string `json:"taxId"`
	// IE is the state registration number.
	IE string `json:"ie"`
	// IM is the municipal registration number.
	IM string `json:"im,omitempty"`
	// Email is the contact email.
	Email string `json:"email"`
	// Tel is the primary landline phone.
	Tel string `json:"tel,omitempty"`
	// Tel2 is the secondary landline phone.
	Tel2 string `json:"tel2,omitempty"`
	// Cell is the mobile phone.
	Cell string `json:"cell"`
	// Address is the recipient address.
	Address FiscalAddress `json:"address"`
}
```

FiscalDestination describes the recipient company of a fiscal document.

**Campos:**

- `CompanyName` (`string`) — tag ``json:"companyName"``: CompanyName is the recipient company name.
- `TaxType` (`string`) — tag ``json:"taxType"``: TaxType is the tax regime type.
- `TaxID` (`string`) — tag ``json:"taxId"``: TaxID is the recipient tax identifier.
- `IE` (`string`) — tag ``json:"ie"``: IE is the state registration number.
- `IM` (`string`) — tag ``json:"im,omitempty"``: IM is the municipal registration number.
- `Email` (`string`) — tag ``json:"email"``: Email is the contact email.
- `Tel` (`string`) — tag ``json:"tel,omitempty"``: Tel is the primary landline phone.
- `Tel2` (`string`) — tag ``json:"tel2,omitempty"``: Tel2 is the secondary landline phone.
- `Cell` (`string`) — tag ``json:"cell"``: Cell is the mobile phone.
- `Address` (`FiscalAddress`) — tag ``json:"address"``: Address is the recipient address.

#### `type FiscalDocument` (struct)

```go
type FiscalDocument struct {
	// Document holds fiscal document metadata and tax details.
	Document FiscalDocumentInfo `json:"document"`
	// Source describes the issuing party.
	Source FiscalSource `json:"source"`
	// Destination describes the destination party.
	Destination FiscalDestination `json:"destination"`
	// Sale describes the associated sale.
	Sale FiscalSale `json:"sale"`
	// Client describes the associated client.
	Client FiscalClient `json:"client"`
	// Product identifies the associated product.
	Product SubscriptionInvoiceProduct `json:"product"`
	// GeneratedByNewSystem reports whether the buyer document came from the new engine.
	GeneratedByNewSystem bool `json:"generatedByNewSystem,omitempty"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

FiscalDocument is the central fiscal document type returned by both
ListBuyerFiscalDocuments and ListAffiliateFiscalDocuments.

**Campos:**

- `Document` (`FiscalDocumentInfo`) — tag ``json:"document"``: Document holds fiscal document metadata and tax details.
- `Source` (`FiscalSource`) — tag ``json:"source"``: Source describes the issuing party.
- `Destination` (`FiscalDestination`) — tag ``json:"destination"``: Destination describes the destination party.
- `Sale` (`FiscalSale`) — tag ``json:"sale"``: Sale describes the associated sale.
- `Client` (`FiscalClient`) — tag ``json:"client"``: Client describes the associated client.
- `Product` (`SubscriptionInvoiceProduct`) — tag ``json:"product"``: Product identifies the associated product.
- `GeneratedByNewSystem` (`bool`) — tag ``json:"generatedByNewSystem,omitempty"``: GeneratedByNewSystem reports whether the buyer document came from the new engine.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API.

**Métodos:**

```go
func (v FiscalDocument) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [FiscalDocument] merged with any unknown fields preserved in Extra.

```go
func (v *FiscalDocument) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [FiscalDocument] and preserves unknown JSON keys in Extra.

#### `type FiscalDocumentInfo` (struct)

```go
type FiscalDocumentInfo struct {
	// ID is the fiscal document identifier.
	ID string `json:"id"`
	// Name is the document name.
	Name string `json:"name"`
	// Status is the current fiscal document status.
	Status FiscalDocumentStatus `json:"status"`
	// Type is the fiscal document type.
	Type string `json:"type"`
	// BaseValue is the base monetary value.
	BaseValue Money `json:"baseValue"`
	// EmissionDate is the emission timestamp.
	EmissionDate string `json:"emissionDate"`
	// ReferenceDate is the reference timestamp.
	ReferenceDate string `json:"referenceDate"`
	// ProcessingDate is the processing timestamp.
	ProcessingDate string `json:"processingDate"`
	// FileStatus is the file generation status (present on affiliate documents).
	FileStatus string `json:"fileStatus,omitempty"`
	// TaxBase is the exact tax base amount (present on affiliate documents).
	TaxBase Decimal `json:"taxBase,omitzero"`
	// BasePercent is the exact base percentage (present on affiliate documents).
	BasePercent Decimal `json:"basePercent,omitzero"`
	// TaxValue is the tax monetary amount (present on affiliate documents).
	TaxValue *Money `json:"taxValue,omitzero"`
	// Taxation holds tax classification codes (present on buyer documents).
	Taxation *FiscalTaxation `json:"taxation,omitzero"`
}
```

FiscalDocumentInfo holds core metadata of a fiscal document.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the fiscal document identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the document name.
- `Status` (`FiscalDocumentStatus`) — tag ``json:"status"``: Status is the current fiscal document status.
- `Type` (`string`) — tag ``json:"type"``: Type is the fiscal document type.
- `BaseValue` (`Money`) — tag ``json:"baseValue"``: BaseValue is the base monetary value.
- `EmissionDate` (`string`) — tag ``json:"emissionDate"``: EmissionDate is the emission timestamp.
- `ReferenceDate` (`string`) — tag ``json:"referenceDate"``: ReferenceDate is the reference timestamp.
- `ProcessingDate` (`string`) — tag ``json:"processingDate"``: ProcessingDate is the processing timestamp.
- `FileStatus` (`string`) — tag ``json:"fileStatus,omitempty"``: FileStatus is the file generation status (present on affiliate documents).
- `TaxBase` (`Decimal`) — tag ``json:"taxBase,omitzero"``: TaxBase is the exact tax base amount (present on affiliate documents).
- `BasePercent` (`Decimal`) — tag ``json:"basePercent,omitzero"``: BasePercent is the exact base percentage (present on affiliate documents).
- `TaxValue` (`*Money`) — tag ``json:"taxValue,omitzero"``: TaxValue is the tax monetary amount (present on affiliate documents).
- `Taxation` (`*FiscalTaxation`) — tag ``json:"taxation,omitzero"``: Taxation holds tax classification codes (present on buyer documents).

#### `type FiscalDocumentStatus` (named)

```go
type FiscalDocumentStatus string
```

FiscalDocumentStatus identifies the processing status of a fiscal document.

#### `type FiscalDocumentStatusResult` (struct)

```go
type FiscalDocumentStatusResult struct {
	// Updated reports whether the status was updated.
	Updated bool `json:"updated"`
}
```

FiscalDocumentStatusResult is the response returned when changing a fiscal
document status.

**Campos:**

- `Updated` (`bool`) — tag ``json:"updated"``: Updated reports whether the status was updated.

#### `type FiscalSale` (struct)

```go
type FiscalSale struct {
	// ID is the sale identifier.
	ID string `json:"id"`
	// PaymentDate is the payment timestamp.
	PaymentDate string `json:"paymentDate"`
	// Total is the sale total amount.
	Total Money `json:"total"`
}
```

FiscalSale describes the sale linked to a fiscal document.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the sale identifier.
- `PaymentDate` (`string`) — tag ``json:"paymentDate"``: PaymentDate is the payment timestamp.
- `Total` (`Money`) — tag ``json:"total"``: Total is the sale total amount.

#### `type FiscalSource` (struct)

```go
type FiscalSource struct {
	// TaxType is the tax regime type.
	TaxType string `json:"taxType,omitempty"`
	// CompanyName is the legal company name.
	CompanyName string `json:"companyName"`
	// Document is the tax identifier (CPF/CNPJ).
	Document string `json:"document"`
	// IE is the state registration number.
	IE string `json:"ie"`
	// IM is the municipal registration number.
	IM string `json:"im,omitempty"`
	// Email is the contact email.
	Email string `json:"email"`
	// Tel is the primary landline phone.
	Tel string `json:"tel,omitempty"`
	// Tel2 is the secondary landline phone.
	Tel2 string `json:"tel2"`
	// Cell is the mobile phone.
	Cell string `json:"cell,omitempty"`
	// Address is the issuer address.
	Address FiscalAddress `json:"address"`
}
```

FiscalSource describes the issuing party of a fiscal document.

**Campos:**

- `TaxType` (`string`) — tag ``json:"taxType,omitempty"``: TaxType is the tax regime type.
- `CompanyName` (`string`) — tag ``json:"companyName"``: CompanyName is the legal company name.
- `Document` (`string`) — tag ``json:"document"``: Document is the tax identifier (CPF/CNPJ).
- `IE` (`string`) — tag ``json:"ie"``: IE is the state registration number.
- `IM` (`string`) — tag ``json:"im,omitempty"``: IM is the municipal registration number.
- `Email` (`string`) — tag ``json:"email"``: Email is the contact email.
- `Tel` (`string`) — tag ``json:"tel,omitempty"``: Tel is the primary landline phone.
- `Tel2` (`string`) — tag ``json:"tel2"``: Tel2 is the secondary landline phone.
- `Cell` (`string`) — tag ``json:"cell,omitempty"``: Cell is the mobile phone.
- `Address` (`FiscalAddress`) — tag ``json:"address"``: Address is the issuer address.

#### `type FiscalTaxation` (struct)

```go
type FiscalTaxation struct {
	// NBS is the Brazilian Service Nomenclature entry.
	NBS FiscalCodeDescription `json:"nbs"`
	// TaxClassification is the tax classification entry.
	TaxClassification FiscalCodeDescription `json:"taxClassification"`
	// OperationIndicator is the fiscal operation indicator entry.
	OperationIndicator FiscalCodeDescription `json:"operationIndicator"`
}
```

FiscalTaxation holds NBS, tax classification, and operation indicator fields
on buyer fiscal documents.

**Campos:**

- `NBS` (`FiscalCodeDescription`) — tag ``json:"nbs"``: NBS is the Brazilian Service Nomenclature entry.
- `TaxClassification` (`FiscalCodeDescription`) — tag ``json:"taxClassification"``: TaxClassification is the tax classification entry.
- `OperationIndicator` (`FiscalCodeDescription`) — tag ``json:"operationIndicator"``: OperationIndicator is the fiscal operation indicator entry.

#### `type HeyCampCommentEntry` (struct)

```go
type HeyCampCommentEntry struct {
	// ID is the comment or reply identifier.
	ID int64 `json:"id"`
	// Text is the comment or reply text.
	Text string `json:"text"`
	// CreatedAt is when the comment or reply was posted.
	CreatedAt string `json:"createdAt"`
	// Member identifies the author.
	Member HeyCampMemberRef `json:"member"`
}
```

HeyCampCommentEntry represents a single comment or reply on a HeyCamp post.

**Campos:**

- `ID` (`int64`) — tag ``json:"id"``: ID is the comment or reply identifier.
- `Text` (`string`) — tag ``json:"text"``: Text is the comment or reply text.
- `CreatedAt` (`string`) — tag ``json:"createdAt"``: CreatedAt is when the comment or reply was posted.
- `Member` (`HeyCampMemberRef`) — tag ``json:"member"``: Member identifies the author.

#### `type HeyCampDaysOptions` (struct)

```go
type HeyCampDaysOptions struct {
	// Days limits the lookback window in days.
	Days int
}
```

HeyCampDaysOptions configures the days lookback query parameter.

**Campos:**

- `Days` (`int`): Days limits the lookback window in days.

#### `type HeyCampInvitation` (struct)

```go
type HeyCampInvitation struct {
	// ID is the invitation identifier.
	ID int64 `json:"id"`
	// Email is the invitee email (returned by ListInvitations).
	Email string `json:"email,omitempty"`
	// InvitedBy is the inviter member ID (returned by ListInvitations).
	InvitedBy int64 `json:"invitedBy,omitempty"`
	// CreatedAt is when the invitation was created (returned by ListInvitations).
	CreatedAt string `json:"createdAt,omitempty"`
	// RedeemedAt is when the invitation was redeemed (returned by ListInvitations).
	RedeemedAt string `json:"redeemedAt,omitempty"`
	// InvitationURL is the invitation link.
	InvitationURL string `json:"invitationUrl"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

HeyCampInvitation represents a community invitation returned by
CreateInvitation and ListInvitations.

**Campos:**

- `ID` (`int64`) — tag ``json:"id"``: ID is the invitation identifier.
- `Email` (`string`) — tag ``json:"email,omitempty"``: Email is the invitee email (returned by ListInvitations).
- `InvitedBy` (`int64`) — tag ``json:"invitedBy,omitempty"``: InvitedBy is the inviter member ID (returned by ListInvitations).
- `CreatedAt` (`string`) — tag ``json:"createdAt,omitempty"``: CreatedAt is when the invitation was created (returned by ListInvitations).
- `RedeemedAt` (`string`) — tag ``json:"redeemedAt,omitempty"``: RedeemedAt is when the invitation was redeemed (returned by ListInvitations).
- `InvitationURL` (`string`) — tag ``json:"invitationUrl"``: InvitationURL is the invitation link.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API.

**Métodos:**

```go
func (v HeyCampInvitation) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [HeyCampInvitation] merged with any unknown fields preserved in Extra.

```go
func (v *HeyCampInvitation) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [HeyCampInvitation] and preserves unknown JSON keys in Extra.

#### `type HeyCampMember` (struct)

```go
type HeyCampMember struct {
	// ID is the member identifier.
	ID int64 `json:"id"`
	// Email is the member's email address.
	Email string `json:"email"`
	// Name is the member's display name.
	Name string `json:"name"`
	// CreatedAt is when the member joined.
	CreatedAt string `json:"createdAt"`
	// DeletedAt is the optional deletion timestamp.
	DeletedAt string `json:"deletedAt,omitempty"`
	// Origin is the member acquisition origin.
	Origin string `json:"origin,omitempty"`
	// ReferrerURL is the member referrer URL.
	ReferrerURL string `json:"referrerUrl,omitempty"`
	// SocialMedias holds the member's social links.
	SocialMedias *HeyCampSocialMedias `json:"socialMedias,omitzero"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

HeyCampMember is the central HeyCamp member type returned by ListMembers,
GetMember, and UpdateMember.

**Campos:**

- `ID` (`int64`) — tag ``json:"id"``: ID is the member identifier.
- `Email` (`string`) — tag ``json:"email"``: Email is the member's email address.
- `Name` (`string`) — tag ``json:"name"``: Name is the member's display name.
- `CreatedAt` (`string`) — tag ``json:"createdAt"``: CreatedAt is when the member joined.
- `DeletedAt` (`string`) — tag ``json:"deletedAt,omitempty"``: DeletedAt is the optional deletion timestamp.
- `Origin` (`string`) — tag ``json:"origin,omitempty"``: Origin is the member acquisition origin.
- `ReferrerURL` (`string`) — tag ``json:"referrerUrl,omitempty"``: ReferrerURL is the member referrer URL.
- `SocialMedias` (`*HeyCampSocialMedias`) — tag ``json:"socialMedias,omitzero"``: SocialMedias holds the member's social links.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API.

**Métodos:**

```go
func (v HeyCampMember) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [HeyCampMember] merged with any unknown fields preserved in Extra.

```go
func (v *HeyCampMember) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [HeyCampMember] and preserves unknown JSON keys in Extra.

#### `type HeyCampMemberEngagement` (struct)

```go
type HeyCampMemberEngagement struct {
	// ID is the member identifier.
	ID int64 `json:"id"`
	// Name is the member name.
	Name string `json:"name"`
	// Email is the member email.
	Email string `json:"email"`
	// Posts lists posts the member interacted with.
	Posts []HeyCampPostRef `json:"posts"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

HeyCampMemberEngagement represents a member's comment or like activity.

**Campos:**

- `ID` (`int64`) — tag ``json:"id"``: ID is the member identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the member name.
- `Email` (`string`) — tag ``json:"email"``: Email is the member email.
- `Posts` (`[]HeyCampPostRef`) — tag ``json:"posts"``: Posts lists posts the member interacted with.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API.

**Métodos:**

```go
func (v HeyCampMemberEngagement) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [HeyCampMemberEngagement] merged with any unknown fields preserved in Extra.

```go
func (v *HeyCampMemberEngagement) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [HeyCampMemberEngagement] and preserves unknown JSON keys in Extra.

#### `type HeyCampMemberRef` (struct)

```go
type HeyCampMemberRef struct {
	// ID is the member identifier.
	ID int64 `json:"id"`
	// Name is the member name (present on comments).
	Name string `json:"name,omitempty"`
	// Email is the member email (present on posts).
	Email string `json:"email,omitempty"`
}
```

HeyCampMemberRef identifies a member on a post or comment.

**Campos:**

- `ID` (`int64`) — tag ``json:"id"``: ID is the member identifier.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the member name (present on comments).
- `Email` (`string`) — tag ``json:"email,omitempty"``: Email is the member email (present on posts).

#### `type HeyCampPost` (struct)

```go
type HeyCampPost struct {
	// ID is the post identifier.
	ID int64 `json:"id"`
	// Title is the post title.
	Title string `json:"title"`
	// Content is the full post body (returned by GetPost).
	Content string `json:"content,omitempty"`
	// CreatedAt is when the post was created.
	CreatedAt string `json:"createdAt"`
	// UpdatedAt is when the post was last updated.
	UpdatedAt string `json:"updatedAt"`
	// TotalComments is the comment count.
	TotalComments int `json:"totalComments"`
	// TotalLikes is the like count.
	TotalLikes int `json:"totalLikes"`
	// Member identifies the post author.
	Member HeyCampMemberRef `json:"member"`
	// Space identifies the community space.
	Space HeyCampSpace `json:"space"`
	// Tags lists post tags.
	Tags []string `json:"tags"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

HeyCampPost is the central HeyCamp post type returned by ListPosts, GetPost,
TopCommentedPosts, and TopLikedPosts.

**Campos:**

- `ID` (`int64`) — tag ``json:"id"``: ID is the post identifier.
- `Title` (`string`) — tag ``json:"title"``: Title is the post title.
- `Content` (`string`) — tag ``json:"content,omitempty"``: Content is the full post body (returned by GetPost).
- `CreatedAt` (`string`) — tag ``json:"createdAt"``: CreatedAt is when the post was created.
- `UpdatedAt` (`string`) — tag ``json:"updatedAt"``: UpdatedAt is when the post was last updated.
- `TotalComments` (`int`) — tag ``json:"totalComments"``: TotalComments is the comment count.
- `TotalLikes` (`int`) — tag ``json:"totalLikes"``: TotalLikes is the like count.
- `Member` (`HeyCampMemberRef`) — tag ``json:"member"``: Member identifies the post author.
- `Space` (`HeyCampSpace`) — tag ``json:"space"``: Space identifies the community space.
- `Tags` (`[]string`) — tag ``json:"tags"``: Tags lists post tags.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API.

**Métodos:**

```go
func (v HeyCampPost) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [HeyCampPost] merged with any unknown fields preserved in Extra.

```go
func (v *HeyCampPost) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [HeyCampPost] and preserves unknown JSON keys in Extra.

#### `type HeyCampPostComments` (struct)

```go
type HeyCampPostComments struct {
	// ID is the post identifier.
	ID int64 `json:"id"`
	// Title is the post title.
	Title string `json:"title"`
	// CreatedAt is when the post was created.
	CreatedAt string `json:"createdAt"`
	// Member identifies the post author.
	Member HeyCampMemberRef `json:"member"`
	// Comments lists top-level comments on the post.
	Comments []HeyCampCommentEntry `json:"comments"`
	// Replies lists replies to comments on the post.
	Replies []HeyCampCommentEntry `json:"replies"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

HeyCampPostComments represents a post along with its comments and replies
returned by GET /heycamp/v1/comments/on-post/{postId}/community/{communityId}.

**Campos:**

- `ID` (`int64`) — tag ``json:"id"``: ID is the post identifier.
- `Title` (`string`) — tag ``json:"title"``: Title is the post title.
- `CreatedAt` (`string`) — tag ``json:"createdAt"``: CreatedAt is when the post was created.
- `Member` (`HeyCampMemberRef`) — tag ``json:"member"``: Member identifies the post author.
- `Comments` (`[]HeyCampCommentEntry`) — tag ``json:"comments"``: Comments lists top-level comments on the post.
- `Replies` (`[]HeyCampCommentEntry`) — tag ``json:"replies"``: Replies lists replies to comments on the post.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API.

**Métodos:**

```go
func (v HeyCampPostComments) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [HeyCampPostComments] merged with any unknown fields preserved in Extra.

```go
func (v *HeyCampPostComments) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [HeyCampPostComments] and preserves unknown JSON keys in Extra.

#### `type HeyCampPostRef` (struct)

```go
type HeyCampPostRef struct {
	// ID is the post identifier.
	ID int64 `json:"id"`
	// Title is the post title.
	Title string `json:"title"`
}
```

HeyCampPostRef identifies a post in member engagement reports.

**Campos:**

- `ID` (`int64`) — tag ``json:"id"``: ID is the post identifier.
- `Title` (`string`) — tag ``json:"title"``: Title is the post title.

#### `type HeyCampService` (struct)

```go
type HeyCampService struct {
	// client is the owning Eduzz API client.
	client *Client
}
```

HeyCampService provides access to HeyCamp community endpoints under
/heycamp/v1.

**Métodos:**

```go
func (s *HeyCampService) BulkDeleteMembers(ctx context.Context) (StatusMessage, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `StatusMessage`, `*Response`, `error`

BulkDeleteMembers initiates bulk deletion of members
(DELETE /heycamp/v1/members/bulk).

This operation permanently deletes member records and is never retried
automatically.

```go
func (s *HeyCampService) CreateInvitation(ctx context.Context, in CreateHeyCampInvitationInput) (HeyCampInvitation, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateHeyCampInvitationInput`
- **Retornos:** `HeyCampInvitation`, `*Response`, `error`

CreateInvitation creates and sends a community invitation
(POST /heycamp/v1/invitations).

This operation sends an invitation to a person and is never retried
automatically.

```go
func (s *HeyCampService) DeleteMember(ctx context.Context, memberID, communityID string) (StatusMessage, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `memberID string`, `communityID string`
- **Retornos:** `StatusMessage`, `*Response`, `error`

DeleteMember removes a member from a community
(DELETE /heycamp/v1/members/{memberId}/community/{communityId}).

This operation permanently deletes member access and is never retried
automatically.

```go
func (s *HeyCampService) GetMember(ctx context.Context, memberID, communityID string) (HeyCampMember, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `memberID string`, `communityID string`
- **Retornos:** `HeyCampMember`, `*Response`, `error`

GetMember returns details for a member in a community
(GET /heycamp/v1/members/{memberId}/community/{communityId}).

```go
func (s *HeyCampService) GetPost(ctx context.Context, postID, communityID string) (HeyCampPost, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `postID string`, `communityID string`
- **Retornos:** `HeyCampPost`, `*Response`, `error`

GetPost returns a single community post
(GET /heycamp/v1/posts/{postId}/community/{communityId}).

```go
func (s *HeyCampService) ListInvitations(ctx context.Context, communityID string, opts ListHeyCampInvitationsOptions) (Page[HeyCampInvitation], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `communityID string`, `opts ListHeyCampInvitationsOptions`
- **Retornos:** `Page[HeyCampInvitation]`, `*Response`, `error`

ListInvitations lists invitations for a community
(GET /heycamp/v1/invitations/{communityId}).

```go
func (s *HeyCampService) ListMemberComments(ctx context.Context, communityID string, opts ListHeyCampEngagementOptions) (Page[HeyCampMemberEngagement], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `communityID string`, `opts ListHeyCampEngagementOptions`
- **Retornos:** `Page[HeyCampMemberEngagement]`, `*Response`, `error`

ListMemberComments lists member comment engagement in a community
(GET /heycamp/v1/members/community/{communityId}/comments).

```go
func (s *HeyCampService) ListMemberLikes(ctx context.Context, communityID string, opts ListHeyCampEngagementOptions) (Page[HeyCampMemberEngagement], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `communityID string`, `opts ListHeyCampEngagementOptions`
- **Retornos:** `Page[HeyCampMemberEngagement]`, `*Response`, `error`

ListMemberLikes lists member like engagement in a community
(GET /heycamp/v1/members/community/{communityId}/likes).

```go
func (s *HeyCampService) ListMembers(ctx context.Context, communityID string, opts ListHeyCampMembersOptions) (Page[HeyCampMember], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `communityID string`, `opts ListHeyCampMembersOptions`
- **Retornos:** `Page[HeyCampMember]`, `*Response`, `error`

ListMembers lists members of a community
(GET /heycamp/v1/members/community/{communityId}).

```go
func (s *HeyCampService) ListPostComments(ctx context.Context, postID, communityID string) (HeyCampPostComments, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `postID string`, `communityID string`
- **Retornos:** `HeyCampPostComments`, `*Response`, `error`

ListPostComments lists comments and replies on a community post
(GET /heycamp/v1/comments/on-post/{postId}/community/{communityId}).

```go
func (s *HeyCampService) ListPosts(ctx context.Context, communityID string, opts PageOptions) (Page[HeyCampPost], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `communityID string`, `opts PageOptions`
- **Retornos:** `Page[HeyCampPost]`, `*Response`, `error`

ListPosts lists posts in a community
(GET /heycamp/v1/posts/community/{communityId}).

```go
func (s *HeyCampService) ListSpaces(ctx context.Context, communityID string, opts PageOptions) (Page[HeyCampSpace], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `communityID string`, `opts PageOptions`
- **Retornos:** `Page[HeyCampSpace]`, `*Response`, `error`

ListSpaces lists spaces in a community
(GET /heycamp/v1/spaces/community/{communityId}).

```go
func (s *HeyCampService) TopCommentedPosts(ctx context.Context, communityID string, opts HeyCampDaysOptions) (ItemsEnvelope[HeyCampPost], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `communityID string`, `opts HeyCampDaysOptions`
- **Retornos:** `ItemsEnvelope[HeyCampPost]`, `*Response`, `error`

TopCommentedPosts returns the most commented posts in a community
(GET /heycamp/v1/posts/community/{communityId}/top/commented).

```go
func (s *HeyCampService) TopLikedPosts(ctx context.Context, communityID string, opts HeyCampDaysOptions) (ItemsEnvelope[HeyCampPost], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `communityID string`, `opts HeyCampDaysOptions`
- **Retornos:** `ItemsEnvelope[HeyCampPost]`, `*Response`, `error`

TopLikedPosts returns the most liked posts in a community
(GET /heycamp/v1/posts/community/{communityId}/top/liked).

```go
func (s *HeyCampService) TotalPostComments(ctx context.Context, communityID string, opts HeyCampDaysOptions) (HeyCampTotalComments, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `communityID string`, `opts HeyCampDaysOptions`
- **Retornos:** `HeyCampTotalComments`, `*Response`, `error`

TotalPostComments returns the total comment count in a community
(GET /heycamp/v1/posts/community/{communityId}/total/comments).

```go
func (s *HeyCampService) UpdateMember(ctx context.Context, memberID string, in UpdateHeyCampMemberInput) (HeyCampMember, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `memberID string`, `in UpdateHeyCampMemberInput`
- **Retornos:** `HeyCampMember`, `*Response`, `error`

UpdateMember updates a HeyCamp member's profile
(PUT /heycamp/v1/members/{memberId}).

This operation mutates member profile data and is never retried automatically.

#### `type HeyCampSocialMedias` (struct)

```go
type HeyCampSocialMedias struct {
	// Instagram is the Instagram profile URL.
	Instagram string `json:"instagram"`
	// Facebook is the Facebook profile URL.
	Facebook string `json:"facebook"`
	// LinkedIn is the LinkedIn profile URL.
	LinkedIn string `json:"linkedin"`
	// X is the X (Twitter) profile URL.
	X string `json:"x"`
}
```

HeyCampSocialMedias holds social media profile links for a [HeyCampMember].

**Campos:**

- `Instagram` (`string`) — tag ``json:"instagram"``: Instagram is the Instagram profile URL.
- `Facebook` (`string`) — tag ``json:"facebook"``: Facebook is the Facebook profile URL.
- `LinkedIn` (`string`) — tag ``json:"linkedin"``: LinkedIn is the LinkedIn profile URL.
- `X` (`string`) — tag ``json:"x"``: X is the X (Twitter) profile URL.

#### `type HeyCampSpace` (struct)

```go
type HeyCampSpace struct {
	// ID is the space identifier.
	ID int64 `json:"id"`
	// Name is the space name.
	Name string `json:"name"`
	// Private reports whether the space is private.
	Private bool `json:"private,omitempty"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

HeyCampSpace represents a space inside a HeyCamp community.

**Campos:**

- `ID` (`int64`) — tag ``json:"id"``: ID is the space identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the space name.
- `Private` (`bool`) — tag ``json:"private,omitempty"``: Private reports whether the space is private.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API.

**Métodos:**

```go
func (v HeyCampSpace) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [HeyCampSpace] merged with any unknown fields preserved in Extra.

```go
func (v *HeyCampSpace) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [HeyCampSpace] and preserves unknown JSON keys in Extra.

#### `type HeyCampTotalComments` (struct)

```go
type HeyCampTotalComments struct {
	// TotalComments is the total number of comments in the period.
	TotalComments int `json:"totalComments"`
}
```

HeyCampTotalComments represents the comment total returned by
GET /heycamp/v1/posts/community/{communityId}/total/comments.

**Campos:**

- `TotalComments` (`int`) — tag ``json:"totalComments"``: TotalComments is the total number of comments in the period.

#### `type ItemsEnvelope` (struct)

```go
type ItemsEnvelope[T any] struct {
	// Items contains the elements returned by the endpoint.
	Items []T `json:"items"`
}
```

ItemsEnvelope wraps endpoints that return a non-paginated list inside an
{"items": [...]} JSON object.

**Campos:**

- `Items` (`[]T`) — tag ``json:"items"``: Items contains the elements returned by the endpoint.

#### `type ListAffiliatesOptions` (struct)

```go
type ListAffiliatesOptions struct {
	// PageOptions controls page and itemsPerPage pagination.
	PageOptions
	// ProductIDs filters by one or more product IDs (comma-joined in productIds).
	ProductIDs []string
}
```

ListAffiliatesOptions filters GET /myeduzz/v1/affiliates.

**Campos:**

- `PageOptions` (`PageOptions`): PageOptions controls page and itemsPerPage pagination.
- `ProductIDs` (`[]string`): ProductIDs filters by one or more product IDs (comma-joined in productIds).

#### `type ListAlpaclassDeliveriesOptions` (struct)

```go
type ListAlpaclassDeliveriesOptions struct {
	// PageOptions controls page and itemsPerPage pagination.
	PageOptions
	// Sort sets the sort field/direction.
	Sort string
}
```

ListAlpaclassDeliveriesOptions filters Alpaclass delivery and delivery-course listings.

**Campos:**

- `PageOptions` (`PageOptions`): PageOptions controls page and itemsPerPage pagination.
- `Sort` (`string`): Sort sets the sort field/direction.

#### `type ListAlpaclassStudentsOptions` (struct)

```go
type ListAlpaclassStudentsOptions struct {
	// PageOptions controls page and itemsPerPage pagination.
	PageOptions
	// Sort sets the sort order.
	Sort string
	// ID filters by student ID.
	ID string
	// Email filters by student email.
	Email string
	// Document filters by student document.
	Document string
	// StartDate filters from this UTC timestamp (formatted with Z suffix).
	StartDate time.Time
	// EndDate filters until this UTC timestamp (formatted with Z suffix).
	EndDate time.Time
	// IsFrozen filters by frozen student status when non-nil.
	IsFrozen *bool
}
```

ListAlpaclassStudentsOptions filters GET /alpaclass/v1/producer/teams/{teamId}/students.

**Campos:**

- `PageOptions` (`PageOptions`): PageOptions controls page and itemsPerPage pagination.
- `Sort` (`string`): Sort sets the sort order.
- `ID` (`string`): ID filters by student ID.
- `Email` (`string`): Email filters by student email.
- `Document` (`string`): Document filters by student document.
- `StartDate` (`time.Time`): StartDate filters from this UTC timestamp (formatted with Z suffix).
- `EndDate` (`time.Time`): EndDate filters until this UTC timestamp (formatted with Z suffix).
- `IsFrozen` (`*bool`): IsFrozen filters by frozen student status when non-nil.

#### `type ListAlpaclassTeamsOptions` (struct)

```go
type ListAlpaclassTeamsOptions struct {
	// Sort sets the sort field/direction.
	Sort string
}
```

ListAlpaclassTeamsOptions filters GET /alpaclass/v1/producer/teams.

**Campos:**

- `Sort` (`string`): Sort sets the sort field/direction.

#### `type ListBlinketAttendancesOptions` (struct)

```go
type ListBlinketAttendancesOptions struct {
	// PageOptions controls page and itemsPerPage pagination.
	PageOptions
	// ID filters by attendance ID query parameter.
	ID string
	// Search filters by participant name, email, or document.
	Search string
	// Order sets sort direction ("asc" or "desc").
	Order string
	// Tickets filters by ticket IDs.
	Tickets string
	// Tags filters by tag IDs.
	Tags string
	// AttendanceSituation filters by check-in situation.
	AttendanceSituation string
	// Status filters by attendance status.
	Status string
	// ModifiedAtGte filters records modified at or after this UTC timestamp.
	ModifiedAtGte time.Time
	// ModifiedAtLte filters records modified at or before this UTC timestamp.
	ModifiedAtLte time.Time
}
```

ListBlinketAttendancesOptions filters GET /blinket/v1/attendance-list/by-event/{id}.

**Campos:**

- `PageOptions` (`PageOptions`): PageOptions controls page and itemsPerPage pagination.
- `ID` (`string`): ID filters by attendance ID query parameter.
- `Search` (`string`): Search filters by participant name, email, or document.
- `Order` (`string`): Order sets sort direction ("asc" or "desc").
- `Tickets` (`string`): Tickets filters by ticket IDs.
- `Tags` (`string`): Tags filters by tag IDs.
- `AttendanceSituation` (`string`): AttendanceSituation filters by check-in situation.
- `Status` (`string`): Status filters by attendance status.
- `ModifiedAtGte` (`time.Time`): ModifiedAtGte filters records modified at or after this UTC timestamp.
- `ModifiedAtLte` (`time.Time`): ModifiedAtLte filters records modified at or before this UTC timestamp.

#### `type ListBlinketEventsOptions` (struct)

```go
type ListBlinketEventsOptions struct {
	// PageOptions controls page and itemsPerPage pagination.
	PageOptions
	// Order sets sort direction ("asc" or "desc").
	Order string
	// Type filters by event format ("online", "presential", "live").
	Type string
	// Search filters by search text.
	Search string
	// StartDate filters from this UTC timestamp (formatted with Z suffix).
	StartDate time.Time
	// EndDate filters until this UTC timestamp (formatted with Z suffix).
	EndDate time.Time
}
```

ListBlinketEventsOptions filters GET /blinket/v1/events.

**Campos:**

- `PageOptions` (`PageOptions`): PageOptions controls page and itemsPerPage pagination.
- `Order` (`string`): Order sets sort direction ("asc" or "desc").
- `Type` (`string`): Type filters by event format ("online", "presential", "live").
- `Search` (`string`): Search filters by search text.
- `StartDate` (`time.Time`): StartDate filters from this UTC timestamp (formatted with Z suffix).
- `EndDate` (`time.Time`): EndDate filters until this UTC timestamp (formatted with Z suffix).

#### `type ListChargebacksOptions` (struct)

```go
type ListChargebacksOptions struct {
	// PageOptions controls page and itemsPerPage pagination.
	PageOptions
	// StartDate is the required inclusive start timestamp (formatted in UTC Z).
	StartDate time.Time
	// EndDate is the required inclusive end timestamp (formatted in UTC Z).
	EndDate time.Time
	// ID filters by sale ID.
	ID int64
	// ChargebackStatus filters by chargeback status.
	ChargebackStatus ChargebackStatus
	// BuyerEmail filters by buyer email.
	BuyerEmail string
}
```

ListChargebacksOptions filters GET /myeduzz/v1/sales/chargebacks.

**Campos:**

- `PageOptions` (`PageOptions`): PageOptions controls page and itemsPerPage pagination.
- `StartDate` (`time.Time`): StartDate is the required inclusive start timestamp (formatted in UTC Z).
- `EndDate` (`time.Time`): EndDate is the required inclusive end timestamp (formatted in UTC Z).
- `ID` (`int64`): ID filters by sale ID.
- `ChargebackStatus` (`ChargebackStatus`): ChargebackStatus filters by chargeback status.
- `BuyerEmail` (`string`): BuyerEmail filters by buyer email.

#### `type ListCustomersOptions` (struct)

```go
type ListCustomersOptions struct {
	// PageOptions controls page and itemsPerPage pagination.
	PageOptions
	// Order sets sort direction ("asc" or "desc").
	Order string
	// StartDate filters from this UTC timestamp (formatted with Z suffix).
	StartDate time.Time
	// EndDate filters until this UTC timestamp (formatted with Z suffix).
	EndDate time.Time
}
```

ListCustomersOptions filters GET /myeduzz/v1/customers.

**Campos:**

- `PageOptions` (`PageOptions`): PageOptions controls page and itemsPerPage pagination.
- `Order` (`string`): Order sets sort direction ("asc" or "desc").
- `StartDate` (`time.Time`): StartDate filters from this UTC timestamp (formatted with Z suffix).
- `EndDate` (`time.Time`): EndDate filters until this UTC timestamp (formatted with Z suffix).

#### `type ListFinancialStatementOptions` (struct)

```go
type ListFinancialStatementOptions struct {
	// PageOptions controls page and itemsPerPage pagination.
	PageOptions
	// StartDate is the required inclusive start timestamp (formatted in UTC Z).
	StartDate time.Time
	// EndDate is the required inclusive end timestamp (formatted in UTC Z).
	EndDate time.Time
	// SaleID filters entries by a specific sale ID.
	SaleID int64
}
```

ListFinancialStatementOptions filters GET /myeduzz/v2/financial/statement.

**Campos:**

- `PageOptions` (`PageOptions`): PageOptions controls page and itemsPerPage pagination.
- `StartDate` (`time.Time`): StartDate is the required inclusive start timestamp (formatted in UTC Z).
- `EndDate` (`time.Time`): EndDate is the required inclusive end timestamp (formatted in UTC Z).
- `SaleID` (`int64`): SaleID filters entries by a specific sale ID.

#### `type ListFiscalDocumentsOptions` (struct)

```go
type ListFiscalDocumentsOptions struct {
	// PageOptions controls page and itemsPerPage pagination.
	PageOptions
	// StartDate is the required inclusive start timestamp (formatted in UTC Z).
	StartDate time.Time
	// EndDate is the required inclusive end timestamp (formatted in UTC Z).
	EndDate time.Time
	// Status filters by fiscal document status.
	Status FiscalDocumentStatus
	// Name filters by party name.
	Name string
	// Email filters by party email.
	Email string
	// SaleID filters by sale ID.
	SaleID string
	// ProductID filters by product ID.
	ProductID string
	// DocumentID filters by fiscal document ID.
	DocumentID string
}
```

ListFiscalDocumentsOptions filters buyer and affiliate fiscal document listings.

**Campos:**

- `PageOptions` (`PageOptions`): PageOptions controls page and itemsPerPage pagination.
- `StartDate` (`time.Time`): StartDate is the required inclusive start timestamp (formatted in UTC Z).
- `EndDate` (`time.Time`): EndDate is the required inclusive end timestamp (formatted in UTC Z).
- `Status` (`FiscalDocumentStatus`): Status filters by fiscal document status.
- `Name` (`string`): Name filters by party name.
- `Email` (`string`): Email filters by party email.
- `SaleID` (`string`): SaleID filters by sale ID.
- `ProductID` (`string`): ProductID filters by product ID.
- `DocumentID` (`string`): DocumentID filters by fiscal document ID.

#### `type ListHeyCampEngagementOptions` (struct)

```go
type ListHeyCampEngagementOptions struct {
	// PageOptions controls page and itemsPerPage pagination.
	PageOptions
	// Days limits the lookback window in days.
	Days int
}
```

ListHeyCampEngagementOptions filters member engagement endpoints.

**Campos:**

- `PageOptions` (`PageOptions`): PageOptions controls page and itemsPerPage pagination.
- `Days` (`int`): Days limits the lookback window in days.

#### `type ListHeyCampInvitationsOptions` (struct)

```go
type ListHeyCampInvitationsOptions struct {
	// PageOptions controls page and itemsPerPage pagination.
	PageOptions
	// Status filters by invitation status ("accepted" or "pending").
	Status string
}
```

ListHeyCampInvitationsOptions filters GET /heycamp/v1/invitations/{communityId}.

**Campos:**

- `PageOptions` (`PageOptions`): PageOptions controls page and itemsPerPage pagination.
- `Status` (`string`): Status filters by invitation status ("accepted" or "pending").

#### `type ListHeyCampMembersOptions` (struct)

```go
type ListHeyCampMembersOptions struct {
	// PageOptions controls page and itemsPerPage pagination.
	PageOptions
	// StartDate filters from this UTC timestamp (formatted with Z suffix).
	StartDate time.Time
	// EndDate filters until this UTC timestamp (formatted with Z suffix).
	EndDate time.Time
	// Status filters by member status ("active" or "deleted").
	Status string
}
```

ListHeyCampMembersOptions filters GET /heycamp/v1/members/community/{communityId}.

**Campos:**

- `PageOptions` (`PageOptions`): PageOptions controls page and itemsPerPage pagination.
- `StartDate` (`time.Time`): StartDate filters from this UTC timestamp (formatted with Z suffix).
- `EndDate` (`time.Time`): EndDate filters until this UTC timestamp (formatted with Z suffix).
- `Status` (`string`): Status filters by member status ("active" or "deleted").

#### `type ListNutrorCommentsOptions` (struct)

```go
type ListNutrorCommentsOptions struct {
	// PageOptions controls page and itemsPerPage pagination.
	PageOptions
	// CourseID filters by course ID.
	CourseID int64
	// LessonID filters by lesson ID.
	LessonID int64
	// Status filters by moderation status ("approved", "rejected", "inModeration").
	Status string
	// Favorite filters by favorite flag when non-nil.
	Favorite *bool
	// Answered filters by answered flag when non-nil.
	Answered *bool
	// Read filters by read flag when non-nil.
	Read *bool
	// Fixed filters by pinned flag when non-nil.
	Fixed *bool
	// Email filters by author email.
	Email string
}
```

ListNutrorCommentsOptions filters GET /nutror/v1/comments.

**Campos:**

- `PageOptions` (`PageOptions`): PageOptions controls page and itemsPerPage pagination.
- `CourseID` (`int64`): CourseID filters by course ID.
- `LessonID` (`int64`): LessonID filters by lesson ID.
- `Status` (`string`): Status filters by moderation status ("approved", "rejected", "inModeration").
- `Favorite` (`*bool`): Favorite filters by favorite flag when non-nil.
- `Answered` (`*bool`): Answered filters by answered flag when non-nil.
- `Read` (`*bool`): Read filters by read flag when non-nil.
- `Fixed` (`*bool`): Fixed filters by pinned flag when non-nil.
- `Email` (`string`): Email filters by author email.

#### `type ListNutrorStudentsOptions` (struct)

```go
type ListNutrorStudentsOptions struct {
	// PageOptions controls page and itemsPerPage pagination.
	PageOptions
	// ID filters by student ID.
	ID string
	// Email filters by student email.
	Email string
}
```

ListNutrorStudentsOptions filters GET /nutror/v1/students.

**Campos:**

- `PageOptions` (`PageOptions`): PageOptions controls page and itemsPerPage pagination.
- `ID` (`string`): ID filters by student ID.
- `Email` (`string`): Email filters by student email.

#### `type ListSafeVideoMediasOptions` (struct)

```go
type ListSafeVideoMediasOptions struct {
	// ID filters by media ID.
	ID string
	// Title filters by media title.
	Title string
	// Type filters by media type.
	Type string
}
```

ListSafeVideoMediasOptions filters GET /safevideo/v1/medias.

**Campos:**

- `ID` (`string`): ID filters by media ID.
- `Title` (`string`): Title filters by media title.
- `Type` (`string`): Type filters by media type.

#### `type ListSalesOptions` (struct)

```go
type ListSalesOptions struct {
	// PageOptions controls page and itemsPerPage pagination.
	PageOptions
	// StartDate is the required inclusive start of the date range (formatted in UTC Z).
	StartDate time.Time
	// EndDate is the required inclusive end of the date range (formatted in UTC Z).
	EndDate time.Time
	// ReferenceDate selects which timestamp StartDate/EndDate filter ("dueDate", "paidAt", "createdAt", "updatedAt").
	ReferenceDate string
	// ContractID filters by subscription contract ID.
	ContractID int64
	// Status filters by sale status.
	Status SaleStatus
	// ProductID filters by product ID.
	ProductID int64
	// AffiliateID filters by affiliate ID.
	AffiliateID int64
	// BuyerEmail filters by buyer email.
	BuyerEmail string
	// BuyerDocument filters by buyer tax document.
	BuyerDocument string
}
```

ListSalesOptions filters GET /myeduzz/v1/sales. StartDate and EndDate are
always formatted in UTC with a "Z" suffix.

**Campos:**

- `PageOptions` (`PageOptions`): PageOptions controls page and itemsPerPage pagination.
- `StartDate` (`time.Time`): StartDate is the required inclusive start of the date range (formatted in UTC Z).
- `EndDate` (`time.Time`): EndDate is the required inclusive end of the date range (formatted in UTC Z).
- `ReferenceDate` (`string`): ReferenceDate selects which timestamp StartDate/EndDate filter ("dueDate", "paidAt", "createdAt", "updatedAt").
- `ContractID` (`int64`): ContractID filters by subscription contract ID.
- `Status` (`SaleStatus`): Status filters by sale status.
- `ProductID` (`int64`): ProductID filters by product ID.
- `AffiliateID` (`int64`): AffiliateID filters by affiliate ID.
- `BuyerEmail` (`string`): BuyerEmail filters by buyer email.
- `BuyerDocument` (`string`): BuyerDocument filters by buyer tax document.

#### `type ListSubscriptionsOptions` (struct)

```go
type ListSubscriptionsOptions struct {
	// PageOptions controls page and itemsPerPage pagination.
	PageOptions
	// StartDate filters from this UTC timestamp (formatted with Z suffix).
	StartDate time.Time
	// EndDate filters until this UTC timestamp (formatted with Z suffix).
	EndDate time.Time
	// FilterBy selects whether dates filter by "creation" or "update".
	FilterBy string
}
```

ListSubscriptionsOptions filters GET /myeduzz/v1/subscriptions.

**Campos:**

- `PageOptions` (`PageOptions`): PageOptions controls page and itemsPerPage pagination.
- `StartDate` (`time.Time`): StartDate filters from this UTC timestamp (formatted with Z suffix).
- `EndDate` (`time.Time`): EndDate filters until this UTC timestamp (formatted with Z suffix).
- `FilterBy` (`string`): FilterBy selects whether dates filter by "creation" or "update".

#### `type ListWebhookSubscriptionsOptions` (struct)

```go
type ListWebhookSubscriptionsOptions struct {
	// ID filters by subscription identifier.
	ID string
	// Email filters by account email.
	Email string
}
```

ListWebhookSubscriptionsOptions filters GET /webhook/v1/subscription.

**Campos:**

- `ID` (`string`): ID filters by subscription identifier.
- `Email` (`string`): Email filters by account email.

#### `type Money` (struct)

```go
type Money struct {
	// Currency is the ISO 4217 currency code (for example, "BRL").
	Currency string `json:"currency"`
	// Value is the exact monetary amount.
	Value Decimal `json:"value"`
}
```

Money represents an exact monetary value and currency code as returned and
accepted by the Eduzz API. It avoids float64 to prevent precision loss.

**Campos:**

- `Currency` (`string`) — tag ``json:"currency"``: Currency is the ISO 4217 currency code (for example, "BRL").
- `Value` (`Decimal`) — tag ``json:"value"``: Value is the exact monetary amount.

#### `type MyEduzzPhone` (struct)

```go
type MyEduzzPhone struct {
	// CountryCode is the international calling code.
	CountryCode string `json:"countryCode"`
	// AreaCode is the regional area code.
	AreaCode string `json:"areaCode"`
	// Number is the subscriber phone number.
	Number string `json:"number"`
}
```

MyEduzzPhone represents a structured phone number returned by MyEduzz
subscription and customer endpoints.

**Campos:**

- `CountryCode` (`string`) — tag ``json:"countryCode"``: CountryCode is the international calling code.
- `AreaCode` (`string`) — tag ``json:"areaCode"``: AreaCode is the regional area code.
- `Number` (`string`) — tag ``json:"number"``: Number is the subscriber phone number.

#### `type MyEduzzService` (struct)

```go
type MyEduzzService struct {
	// client is the owning Eduzz API client.
	client *Client
}
```

MyEduzzService provides access to MyEduzz sales, subscriptions, products,
customers, affiliates, and financial endpoints.

**Métodos:**

```go
func (s *MyEduzzService) AddAdditionalCharge(ctx context.Context, in AdditionalChargeInput) (AdditionalCharge, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in AdditionalChargeInput`
- **Retornos:** `AdditionalCharge`, `*Response`, `error`

AddAdditionalCharge adds an extra charge to the next invoice of a
subscription (POST /myeduzz/v1/subscriptions/additional-charges).

This operation affects customer billing and is never retried automatically.

```go
func (s *MyEduzzService) AffiliateFiscalDocumentsIter(ctx context.Context, opts ListFiscalDocumentsOptions) iter.Seq2[FiscalDocument, error]
```

- **Parâmetros:** `ctx context.Context`, `opts ListFiscalDocumentsOptions`
- **Retornos:** `iter.Seq2[FiscalDocument, error]`

AffiliateFiscalDocumentsIter returns an iterator over affiliate fiscal documents.

```go
func (s *MyEduzzService) AffiliatesIter(ctx context.Context, opts ListAffiliatesOptions) iter.Seq2[Affiliate, error]
```

- **Parâmetros:** `ctx context.Context`, `opts ListAffiliatesOptions`
- **Retornos:** `iter.Seq2[Affiliate, error]`

AffiliatesIter returns an iterator over all affiliates matching opts.

```go
func (s *MyEduzzService) BulkCancelSubscriptions(ctx context.Context, in BulkCancelSubscriptionsInput) (BulkCancelResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in BulkCancelSubscriptionsInput`
- **Retornos:** `BulkCancelResult`, `*Response`, `error`

BulkCancelSubscriptions requests asynchronous cancellation of multiple
subscriptions (POST /myeduzz/v1/subscriptions/bulk-cancel).

Because Eduzz queues bulk cancellations asynchronously (HTTP 202), Results
stays empty unless the server explicitly returns per-item entries; confirm
completion by querying each subscription via [MyEduzzService.GetSubscription].

This operation affects customer billing and is never retried automatically.

```go
func (s *MyEduzzService) BuyerFiscalDocumentsIter(ctx context.Context, opts ListFiscalDocumentsOptions) iter.Seq2[FiscalDocument, error]
```

- **Parâmetros:** `ctx context.Context`, `opts ListFiscalDocumentsOptions`
- **Retornos:** `iter.Seq2[FiscalDocument, error]`

BuyerFiscalDocumentsIter returns an iterator over buyer fiscal documents.

```go
func (s *MyEduzzService) ChangeAffiliateFiscalDocumentStatus(ctx context.Context, id string, in ChangeFiscalDocumentStatusInput) (FiscalDocumentStatusResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `in ChangeFiscalDocumentStatusInput`
- **Retornos:** `FiscalDocumentStatusResult`, `*Response`, `error`

ChangeAffiliateFiscalDocumentStatus updates the status of an affiliate fiscal
document (PATCH /myeduzz/v1/financial/affiliate/fiscal-documents/{id}/change-status).

```go
func (s *MyEduzzService) ChangeBuyerFiscalDocumentStatus(ctx context.Context, id string, in ChangeFiscalDocumentStatusInput) (FiscalDocumentStatusResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `in ChangeFiscalDocumentStatusInput`
- **Retornos:** `FiscalDocumentStatusResult`, `*Response`, `error`

ChangeBuyerFiscalDocumentStatus updates the status of a buyer fiscal document
(PATCH /myeduzz/v1/financial/buyer/fiscal-documents/{id}/change-status).

```go
func (s *MyEduzzService) ChangeRecurringDate(ctx context.Context, id string, in ChangeRecurringDateInput) (StatusMessage, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `in ChangeRecurringDateInput`
- **Retornos:** `StatusMessage`, `*Response`, `error`

ChangeRecurringDate changes the recurring billing day of a subscription
(PUT /myeduzz/v1/subscriptions/{id}/recurring-date).

This operation affects customer billing and is never retried automatically.

```go
func (s *MyEduzzService) ChargebacksIter(ctx context.Context, opts ListChargebacksOptions) iter.Seq2[ChargebackItem, error]
```

- **Parâmetros:** `ctx context.Context`, `opts ListChargebacksOptions`
- **Retornos:** `iter.Seq2[ChargebackItem, error]`

ChargebacksIter returns an iterator over all chargebacks matching opts across pages.

```go
func (s *MyEduzzService) CustomersIter(ctx context.Context, opts ListCustomersOptions) iter.Seq2[Customer, error]
```

- **Parâmetros:** `ctx context.Context`, `opts ListCustomersOptions`
- **Retornos:** `iter.Seq2[Customer, error]`

CustomersIter returns an iterator over all MyEduzz customers matching opts.

```go
func (s *MyEduzzService) FinancialStatementIter(ctx context.Context, opts ListFinancialStatementOptions) iter.Seq2[FinancialStatementEntry, error]
```

- **Parâmetros:** `ctx context.Context`, `opts ListFinancialStatementOptions`
- **Retornos:** `iter.Seq2[FinancialStatementEntry, error]`

FinancialStatementIter returns an iterator over all financial statement entries.

```go
func (s *MyEduzzService) GetCustomerByEmail(ctx context.Context, email string) (Customer, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `email string`
- **Retornos:** `Customer`, `*Response`, `error`

GetCustomerByEmail returns customer details by email address
(GET /myeduzz/v1/customers/{email}).

```go
func (s *MyEduzzService) GetProduct(ctx context.Context, id string) (Product, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `Product`, `*Response`, `error`

GetProduct returns details for a single product (GET /myeduzz/v1/products/{id}).

```go
func (s *MyEduzzService) GetSale(ctx context.Context, id string) (Sale, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `Sale`, `*Response`, `error`

GetSale returns the full details of a single sale (GET /myeduzz/v1/sales/{id}).

```go
func (s *MyEduzzService) GetSubscription(ctx context.Context, id string) (Subscription, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `Subscription`, `*Response`, `error`

GetSubscription returns a single subscription by ID
(GET /myeduzz/v1/subscriptions/{id}).

```go
func (s *MyEduzzService) GetSubscriptionCustomer(ctx context.Context, email string) (SubscriptionCustomer, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `email string`
- **Retornos:** `SubscriptionCustomer`, `*Response`, `error`

GetSubscriptionCustomer returns subscriber details and subscriptions by email
(GET /myeduzz/v1/subscriptions/customers/{email}).

```go
func (s *MyEduzzService) ListAffiliateFiscalDocuments(ctx context.Context, opts ListFiscalDocumentsOptions) (Page[FiscalDocument], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListFiscalDocumentsOptions`
- **Retornos:** `Page[FiscalDocument]`, `*Response`, `error`

ListAffiliateFiscalDocuments returns a paginated page of affiliate fiscal
documents (GET /myeduzz/v1/financial/affiliate/fiscal-documents).

```go
func (s *MyEduzzService) ListAffiliates(ctx context.Context, opts ListAffiliatesOptions) (Page[Affiliate], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListAffiliatesOptions`
- **Retornos:** `Page[Affiliate]`, `*Response`, `error`

ListAffiliates returns a paginated page of affiliates
(GET /myeduzz/v1/affiliates).

```go
func (s *MyEduzzService) ListBuyerFiscalDocuments(ctx context.Context, opts ListFiscalDocumentsOptions) (Page[FiscalDocument], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListFiscalDocumentsOptions`
- **Retornos:** `Page[FiscalDocument]`, `*Response`, `error`

ListBuyerFiscalDocuments returns a paginated page of buyer fiscal documents
(GET /myeduzz/v1/financial/buyer/fiscal-documents).

```go
func (s *MyEduzzService) ListChargebacks(ctx context.Context, opts ListChargebacksOptions) (Page[ChargebackItem], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListChargebacksOptions`
- **Retornos:** `Page[ChargebackItem]`, `*Response`, `error`

ListChargebacks returns a paginated page of chargebacks
(GET /myeduzz/v1/sales/chargebacks).

```go
func (s *MyEduzzService) ListCustomers(ctx context.Context, opts ListCustomersOptions) (Page[Customer], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListCustomersOptions`
- **Retornos:** `Page[Customer]`, `*Response`, `error`

ListCustomers returns a paginated page of MyEduzz customers
(GET /myeduzz/v1/customers).

```go
func (s *MyEduzzService) ListFinancialStatement(ctx context.Context, opts ListFinancialStatementOptions) (Page[FinancialStatementEntry], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListFinancialStatementOptions`
- **Retornos:** `Page[FinancialStatementEntry]`, `*Response`, `error`

ListFinancialStatement returns a paginated financial statement
(GET /myeduzz/v2/financial/statement).

```go
func (s *MyEduzzService) ListProductCampaigns(ctx context.Context, id string) ([]ProductCampaign, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `[]ProductCampaign`, `*Response`, `error`

ListProductCampaigns returns the campaigns for a product
(GET /myeduzz/v1/products/{id}/campaigns).

```go
func (s *MyEduzzService) ListProductCoupons(ctx context.Context, opts PageOptions) (Page[ProductCoupon], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts PageOptions`
- **Retornos:** `Page[ProductCoupon]`, `*Response`, `error`

ListProductCoupons returns a paginated page of product coupons
(GET /myeduzz/v1/products/coupons).

```go
func (s *MyEduzzService) ListProductOffers(ctx context.Context, id string) ([]ProductOffer, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `[]ProductOffer`, `*Response`, `error`

ListProductOffers returns the offers for a product
(GET /myeduzz/v1/products/{id}/offers).

```go
func (s *MyEduzzService) ListProductPartners(ctx context.Context, id string) ([]ProductPartner, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `[]ProductPartner`, `*Response`, `error`

ListProductPartners returns the partners/co-producers of a product
(GET /myeduzz/v1/products/{id}/partners).

```go
func (s *MyEduzzService) ListProducts(ctx context.Context, opts PageOptions) (Page[Product], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts PageOptions`
- **Retornos:** `Page[Product]`, `*Response`, `error`

ListProducts returns a paginated page of producer products
(GET /myeduzz/v1/products).

```go
func (s *MyEduzzService) ListSales(ctx context.Context, opts ListSalesOptions) (Page[Sale], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListSalesOptions`
- **Retornos:** `Page[Sale]`, `*Response`, `error`

ListSales returns a paginated page of sales (GET /myeduzz/v1/sales).

```go
func (s *MyEduzzService) ListSubscriptionInvoices(ctx context.Context, id string) (ItemsEnvelope[SubscriptionInvoice], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `ItemsEnvelope[SubscriptionInvoice]`, `*Response`, `error`

ListSubscriptionInvoices returns the invoices of a subscription
(GET /myeduzz/v1/subscriptions/{id}/invoices).

```go
func (s *MyEduzzService) ListSubscriptions(ctx context.Context, opts ListSubscriptionsOptions) (Page[Subscription], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListSubscriptionsOptions`
- **Retornos:** `Page[Subscription]`, `*Response`, `error`

ListSubscriptions returns a paginated page of subscriptions
(GET /myeduzz/v1/subscriptions).

```go
func (s *MyEduzzService) ListTransfers(ctx context.Context, opts PageOptions) (Page[Transfer], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts PageOptions`
- **Retornos:** `Page[Transfer]`, `*Response`, `error`

ListTransfers returns a paginated page of transfers
(GET /myeduzz/v1/financial/transfers).

```go
func (s *MyEduzzService) ProductCouponsIter(ctx context.Context, opts PageOptions) iter.Seq2[ProductCoupon, error]
```

- **Parâmetros:** `ctx context.Context`, `opts PageOptions`
- **Retornos:** `iter.Seq2[ProductCoupon, error]`

ProductCouponsIter returns an iterator over all product coupons across pages.

```go
func (s *MyEduzzService) ProductsIter(ctx context.Context, opts PageOptions) iter.Seq2[Product, error]
```

- **Parâmetros:** `ctx context.Context`, `opts PageOptions`
- **Retornos:** `iter.Seq2[Product, error]`

ProductsIter returns an iterator over all producer products across pages.

```go
func (s *MyEduzzService) ReactivateSubscription(ctx context.Context, id string) (StatusMessage, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `StatusMessage`, `*Response`, `error`

ReactivateSubscription reactivates a subscription contract
(POST /myeduzz/v1/subscriptions/{id}/reactivate).

This operation affects customer billing and is never retried automatically.

```go
func (s *MyEduzzService) SalesIter(ctx context.Context, opts ListSalesOptions) iter.Seq2[Sale, error]
```

- **Parâmetros:** `ctx context.Context`, `opts ListSalesOptions`
- **Retornos:** `iter.Seq2[Sale, error]`

SalesIter returns an iterator over all sales matching opts across pages.

```go
func (s *MyEduzzService) SalesSummary(ctx context.Context, opts SalesSummaryOptions) (SalesSummary, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts SalesSummaryOptions`
- **Retornos:** `SalesSummary`, `*Response`, `error`

SalesSummary returns aggregated sales totals for the given period
(GET /myeduzz/v1/sales/summary).

```go
func (s *MyEduzzService) SendCardChangeEmail(ctx context.Context, id string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `*Response`, `error`

SendCardChangeEmail emails the subscriber a link to update their payment card
(PUT /myeduzz/v1/subscriptions/{id}/send-card-change-email).

This operation sends an email to a person and is never retried automatically.

```go
func (s *MyEduzzService) SubscriptionsIter(ctx context.Context, opts ListSubscriptionsOptions) iter.Seq2[Subscription, error]
```

- **Parâmetros:** `ctx context.Context`, `opts ListSubscriptionsOptions`
- **Retornos:** `iter.Seq2[Subscription, error]`

SubscriptionsIter returns an iterator over all subscriptions matching opts.

```go
func (s *MyEduzzService) TransfersIter(ctx context.Context, opts PageOptions) iter.Seq2[Transfer, error]
```

- **Parâmetros:** `ctx context.Context`, `opts PageOptions`
- **Retornos:** `iter.Seq2[Transfer, error]`

TransfersIter returns an iterator over all transfers across pages.

#### `type NutrorAnswer` (struct)

```go
type NutrorAnswer struct {
	// ID is the answer identifier.
	ID int64 `json:"id"`
	// Text is the answer text.
	Text string `json:"text"`
	// CreatedAt is when the answer was posted.
	CreatedAt string `json:"createdAt"`
	// Status is the moderation status ("approved" or "rejected").
	Status string `json:"status"`
	// Type is the content format ("html" or "text").
	Type string `json:"type"`
	// Author is the answer author name.
	Author string `json:"author"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

NutrorAnswer represents a reply to a Nutror lesson comment.

**Campos:**

- `ID` (`int64`) — tag ``json:"id"``: ID is the answer identifier.
- `Text` (`string`) — tag ``json:"text"``: Text is the answer text.
- `CreatedAt` (`string`) — tag ``json:"createdAt"``: CreatedAt is when the answer was posted.
- `Status` (`string`) — tag ``json:"status"``: Status is the moderation status ("approved" or "rejected").
- `Type` (`string`) — tag ``json:"type"``: Type is the content format ("html" or "text").
- `Author` (`string`) — tag ``json:"author"``: Author is the answer author name.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API.

**Métodos:**

```go
func (v NutrorAnswer) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [NutrorAnswer] merged with any unknown fields preserved in Extra.

```go
func (v *NutrorAnswer) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [NutrorAnswer] and preserves unknown JSON keys in Extra.

#### `type NutrorCategory` (struct)

```go
type NutrorCategory struct {
	// ID is the category identifier.
	ID int64 `json:"id"`
	// Name is the category name.
	Name string `json:"name"`
}
```

NutrorCategory identifies the category of a [NutrorCourse].

**Campos:**

- `ID` (`int64`) — tag ``json:"id"``: ID is the category identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the category name.

#### `type NutrorComment` (struct)

```go
type NutrorComment struct {
	// ID is the comment identifier.
	ID int64 `json:"id"`
	// Text is the comment content.
	Text string `json:"text"`
	// IsRead reports whether the comment has been marked read.
	IsRead bool `json:"isRead"`
	// IsFavorite reports whether the comment is favorited.
	IsFavorite bool `json:"isFavorite"`
	// CreatedAt is when the comment was posted.
	CreatedAt string `json:"createdAt"`
	// IsFixed reports whether the comment is pinned.
	IsFixed bool `json:"isFixed"`
	// Status is the moderation status ("approved", "rejected", "inModeration").
	Status string `json:"status"`
	// Type is the content format ("html" or "text").
	Type string `json:"type"`
	// Author is the comment author name.
	Author string `json:"author"`
	// LessonID is the lesson identifier where the comment was posted.
	LessonID int64 `json:"lessonId"`
	// IsAnswered reports whether the comment has at least one answer.
	IsAnswered bool `json:"isAnswered"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

NutrorComment represents a lesson comment in Nutror.

**Campos:**

- `ID` (`int64`) — tag ``json:"id"``: ID is the comment identifier.
- `Text` (`string`) — tag ``json:"text"``: Text is the comment content.
- `IsRead` (`bool`) — tag ``json:"isRead"``: IsRead reports whether the comment has been marked read.
- `IsFavorite` (`bool`) — tag ``json:"isFavorite"``: IsFavorite reports whether the comment is favorited.
- `CreatedAt` (`string`) — tag ``json:"createdAt"``: CreatedAt is when the comment was posted.
- `IsFixed` (`bool`) — tag ``json:"isFixed"``: IsFixed reports whether the comment is pinned.
- `Status` (`string`) — tag ``json:"status"``: Status is the moderation status ("approved", "rejected", "inModeration").
- `Type` (`string`) — tag ``json:"type"``: Type is the content format ("html" or "text").
- `Author` (`string`) — tag ``json:"author"``: Author is the comment author name.
- `LessonID` (`int64`) — tag ``json:"lessonId"``: LessonID is the lesson identifier where the comment was posted.
- `IsAnswered` (`bool`) — tag ``json:"isAnswered"``: IsAnswered reports whether the comment has at least one answer.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API.

**Métodos:**

```go
func (v NutrorComment) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [NutrorComment] merged with any unknown fields preserved in Extra.

```go
func (v *NutrorComment) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [NutrorComment] and preserves unknown JSON keys in Extra.

#### `type NutrorCourse` (struct)

```go
type NutrorCourse struct {
	// ID is the course identifier.
	ID int64 `json:"id"`
	// Title is the course title.
	Title string `json:"title"`
	// Description is the course description (returned by GetCourse).
	Description string `json:"description,omitempty"`
	// Hash is the course hash (returned by ListCourses).
	Hash string `json:"hash,omitempty"`
	// CreatedAt is when the course was created (returned by ListCourses).
	CreatedAt string `json:"createdAt,omitempty"`
	// UpdatedAt is when the course was last updated (returned by ListCourses).
	UpdatedAt string `json:"updatedAt,omitempty"`
	// Published reports whether the course is published.
	Published bool `json:"published"`
	// ReplyEmail is the optional reply-to email address.
	ReplyEmail string `json:"replyEmail,omitempty"`
	// DaysAvailable is the optional access duration in days.
	DaysAvailable *int `json:"daysAvailable,omitempty"`
	// ReleaseDate is the course release date.
	ReleaseDate string `json:"releaseDate,omitempty"`
	// ProgressBar reports whether the student progress bar is shown.
	ProgressBar bool `json:"progressBar,omitempty"`
	// PixelFacebook is the optional Meta pixel identifier.
	PixelFacebook string `json:"pixelFacebook,omitempty"`
	// PixelGoogleAnalytics is the optional Google Analytics identifier.
	PixelGoogleAnalytics string `json:"pixelGoogleAnalytics,omitempty"`
	// Duration is the optional course duration.
	Duration *int `json:"duration,omitempty"`
	// CertificateProgress is the minimum progress percentage for certification.
	CertificateProgress *int `json:"certificateProgress,omitempty"`
	// CertificateEnabled reports whether certificates are enabled.
	CertificateEnabled bool `json:"certificateEnabled,omitempty"`
	// SupportExternalURL is the optional external support URL.
	SupportExternalURL string `json:"supportExternalUrl,omitempty"`
	// AllowMultipleAccess reports whether concurrent sessions are allowed.
	AllowMultipleAccess bool `json:"allowMultipleAccess,omitempty"`
	// SecretaryStatus reports whether the student secretary feature is enabled.
	SecretaryStatus bool `json:"secretaryStatus,omitempty"`
	// SecretaryURL is the optional secretary URL.
	SecretaryURL string `json:"secretaryUrl,omitempty"`
	// Customization holds course visual settings (returned by GetCourse).
	Customization *NutrorCourseCustomization `json:"customization,omitzero"`
	// MyEduzzAssociation links the course to MyEduzz (returned by ListCourses).
	MyEduzzAssociation *NutrorMyEduzzAssociation `json:"myEduzzAssociation,omitzero"`
	// Category identifies the course category (returned by ListCourses).
	Category *NutrorCategory `json:"category,omitzero"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

NutrorCourse is the central Nutror course type returned by ListCourses and GetCourse.

**Campos:**

- `ID` (`int64`) — tag ``json:"id"``: ID is the course identifier.
- `Title` (`string`) — tag ``json:"title"``: Title is the course title.
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description is the course description (returned by GetCourse).
- `Hash` (`string`) — tag ``json:"hash,omitempty"``: Hash is the course hash (returned by ListCourses).
- `CreatedAt` (`string`) — tag ``json:"createdAt,omitempty"``: CreatedAt is when the course was created (returned by ListCourses).
- `UpdatedAt` (`string`) — tag ``json:"updatedAt,omitempty"``: UpdatedAt is when the course was last updated (returned by ListCourses).
- `Published` (`bool`) — tag ``json:"published"``: Published reports whether the course is published.
- `ReplyEmail` (`string`) — tag ``json:"replyEmail,omitempty"``: ReplyEmail is the optional reply-to email address.
- `DaysAvailable` (`*int`) — tag ``json:"daysAvailable,omitempty"``: DaysAvailable is the optional access duration in days.
- `ReleaseDate` (`string`) — tag ``json:"releaseDate,omitempty"``: ReleaseDate is the course release date.
- `ProgressBar` (`bool`) — tag ``json:"progressBar,omitempty"``: ProgressBar reports whether the student progress bar is shown.
- `PixelFacebook` (`string`) — tag ``json:"pixelFacebook,omitempty"``: PixelFacebook is the optional Meta pixel identifier.
- `PixelGoogleAnalytics` (`string`) — tag ``json:"pixelGoogleAnalytics,omitempty"``: PixelGoogleAnalytics is the optional Google Analytics identifier.
- `Duration` (`*int`) — tag ``json:"duration,omitempty"``: Duration is the optional course duration.
- `CertificateProgress` (`*int`) — tag ``json:"certificateProgress,omitempty"``: CertificateProgress is the minimum progress percentage for certification.
- `CertificateEnabled` (`bool`) — tag ``json:"certificateEnabled,omitempty"``: CertificateEnabled reports whether certificates are enabled.
- `SupportExternalURL` (`string`) — tag ``json:"supportExternalUrl,omitempty"``: SupportExternalURL is the optional external support URL.
- `AllowMultipleAccess` (`bool`) — tag ``json:"allowMultipleAccess,omitempty"``: AllowMultipleAccess reports whether concurrent sessions are allowed.
- `SecretaryStatus` (`bool`) — tag ``json:"secretaryStatus,omitempty"``: SecretaryStatus reports whether the student secretary feature is enabled.
- `SecretaryURL` (`string`) — tag ``json:"secretaryUrl,omitempty"``: SecretaryURL is the optional secretary URL.
- `Customization` (`*NutrorCourseCustomization`) — tag ``json:"customization,omitzero"``: Customization holds course visual settings (returned by GetCourse).
- `MyEduzzAssociation` (`*NutrorMyEduzzAssociation`) — tag ``json:"myEduzzAssociation,omitzero"``: MyEduzzAssociation links the course to MyEduzz (returned by ListCourses).
- `Category` (`*NutrorCategory`) — tag ``json:"category,omitzero"``: Category identifies the course category (returned by ListCourses).
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API.

**Métodos:**

```go
func (v NutrorCourse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [NutrorCourse] merged with any unknown fields preserved in Extra.

```go
func (v *NutrorCourse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [NutrorCourse] and preserves unknown JSON keys in Extra.

#### `type NutrorCourseCustomization` (struct)

```go
type NutrorCourseCustomization struct {
	// Background is the dark/primary background image URL or color.
	Background string `json:"background"`
	// BackgroundLight is the light background image URL or color.
	BackgroundLight string `json:"backgroundLight,omitempty"`
	// ModulesDefaultImage is the default module cover image URL.
	ModulesDefaultImage string `json:"modulesDefaultImage"`
	// LessonsDefaultImage is the default lesson cover image URL.
	LessonsDefaultImage string `json:"lessonsDefaultImage"`
}
```

NutrorCourseCustomization describes visual customization settings of a [NutrorCourse].

**Campos:**

- `Background` (`string`) — tag ``json:"background"``: Background is the dark/primary background image URL or color.
- `BackgroundLight` (`string`) — tag ``json:"backgroundLight,omitempty"``: BackgroundLight is the light background image URL or color.
- `ModulesDefaultImage` (`string`) — tag ``json:"modulesDefaultImage"``: ModulesDefaultImage is the default module cover image URL.
- `LessonsDefaultImage` (`string`) — tag ``json:"lessonsDefaultImage"``: LessonsDefaultImage is the default lesson cover image URL.

#### `type NutrorEnrollment` (struct)

```go
type NutrorEnrollment struct {
	// ID is the enrollment identifier.
	ID string `json:"id"`
	// CreatedAt is when the enrollment was created.
	CreatedAt string `json:"createdAt"`
	// Status is the enrollment status ("active" or "inactive").
	Status string `json:"status"`
	// AllModulesReleased reports whether all modules are unlocked.
	AllModulesReleased bool `json:"allModulesReleased,omitempty"`
	// ExpiredAt is the optional expiration timestamp.
	ExpiredAt string `json:"expiredAt,omitempty"`
	// AcceptedTermAt is when the student accepted terms, if applicable.
	AcceptedTermAt string `json:"acceptedTermAt,omitempty"`
	// Content describes the enrolled course or package.
	Content NutrorEnrollmentContent `json:"content"`
	// Progress is the completion progress percentage.
	Progress Decimal `json:"progress"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

NutrorEnrollment represents a student's enrollment in Nutror.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the enrollment identifier.
- `CreatedAt` (`string`) — tag ``json:"createdAt"``: CreatedAt is when the enrollment was created.
- `Status` (`string`) — tag ``json:"status"``: Status is the enrollment status ("active" or "inactive").
- `AllModulesReleased` (`bool`) — tag ``json:"allModulesReleased,omitempty"``: AllModulesReleased reports whether all modules are unlocked.
- `ExpiredAt` (`string`) — tag ``json:"expiredAt,omitempty"``: ExpiredAt is the optional expiration timestamp.
- `AcceptedTermAt` (`string`) — tag ``json:"acceptedTermAt,omitempty"``: AcceptedTermAt is when the student accepted terms, if applicable.
- `Content` (`NutrorEnrollmentContent`) — tag ``json:"content"``: Content describes the enrolled course or package.
- `Progress` (`Decimal`) — tag ``json:"progress"``: Progress is the completion progress percentage.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API.

**Métodos:**

```go
func (v NutrorEnrollment) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [NutrorEnrollment] merged with any unknown fields preserved in Extra.

```go
func (v *NutrorEnrollment) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [NutrorEnrollment] and preserves unknown JSON keys in Extra.

#### `type NutrorEnrollmentContent` (struct)

```go
type NutrorEnrollmentContent struct {
	// Type is the content kind ("course" or "package").
	Type string `json:"type"`
	// Courses lists the courses included in the enrollment.
	Courses []NutrorEnrollmentCourse `json:"courses"`
}
```

NutrorEnrollmentContent describes the content linked to a [NutrorEnrollment].

**Campos:**

- `Type` (`string`) — tag ``json:"type"``: Type is the content kind ("course" or "package").
- `Courses` (`[]NutrorEnrollmentCourse`) — tag ``json:"courses"``: Courses lists the courses included in the enrollment.

#### `type NutrorEnrollmentCourse` (struct)

```go
type NutrorEnrollmentCourse struct {
	// Title is the course title.
	Title string `json:"title"`
	// Hash is the unique course hash.
	Hash string `json:"hash"`
}
```

NutrorEnrollmentCourse identifies a course included in a [NutrorEnrollment].

**Campos:**

- `Title` (`string`) — tag ``json:"title"``: Title is the course title.
- `Hash` (`string`) — tag ``json:"hash"``: Hash is the unique course hash.

#### `type NutrorLesson` (struct)

```go
type NutrorLesson struct {
	// ID is the lesson identifier.
	ID int64 `json:"id"`
	// Title is the lesson title.
	Title string `json:"title"`
	// ModuleID is the parent module identifier.
	ModuleID int64 `json:"moduleId"`
	// ModuleTitle is the parent module title.
	ModuleTitle string `json:"moduleTitle"`
	// CourseID is the parent course identifier.
	CourseID int64 `json:"courseId"`
	// CourseTitle is the parent course title.
	CourseTitle string `json:"courseTitle"`
	// Sequence is the optional lesson ordering index.
	Sequence *int `json:"sequence,omitempty"`
	// IsDraft reports whether the lesson is in draft mode.
	IsDraft bool `json:"isDraft"`
	// IsFree reports whether the lesson is free to preview.
	IsFree bool `json:"isFree"`
	// ReleaseDate is the optional lesson release date.
	ReleaseDate string `json:"releaseDate,omitempty"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

NutrorLesson represents a lesson returned by GET /nutror/v1/lessons/{lessonId}.

**Campos:**

- `ID` (`int64`) — tag ``json:"id"``: ID is the lesson identifier.
- `Title` (`string`) — tag ``json:"title"``: Title is the lesson title.
- `ModuleID` (`int64`) — tag ``json:"moduleId"``: ModuleID is the parent module identifier.
- `ModuleTitle` (`string`) — tag ``json:"moduleTitle"``: ModuleTitle is the parent module title.
- `CourseID` (`int64`) — tag ``json:"courseId"``: CourseID is the parent course identifier.
- `CourseTitle` (`string`) — tag ``json:"courseTitle"``: CourseTitle is the parent course title.
- `Sequence` (`*int`) — tag ``json:"sequence,omitempty"``: Sequence is the optional lesson ordering index.
- `IsDraft` (`bool`) — tag ``json:"isDraft"``: IsDraft reports whether the lesson is in draft mode.
- `IsFree` (`bool`) — tag ``json:"isFree"``: IsFree reports whether the lesson is free to preview.
- `ReleaseDate` (`string`) — tag ``json:"releaseDate,omitempty"``: ReleaseDate is the optional lesson release date.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API.

**Métodos:**

```go
func (v NutrorLesson) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [NutrorLesson] merged with any unknown fields preserved in Extra.

```go
func (v *NutrorLesson) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [NutrorLesson] and preserves unknown JSON keys in Extra.

#### `type NutrorModule` (struct)

```go
type NutrorModule struct {
	// ID is the module identifier.
	ID int64 `json:"id"`
	// CourseID is the owning course identifier.
	CourseID string `json:"courseId"`
	// Title is the module title.
	Title string `json:"title"`
	// DaysLocked is the optional number of days before the module unlocks.
	DaysLocked *int `json:"daysLocked,omitempty"`
	// IsDraft reports whether the module is in draft mode.
	IsDraft bool `json:"isDraft"`
	// AvailableDays is the optional availability window in days.
	AvailableDays *int `json:"availableDays,omitempty"`
	// ReleaseDate is the optional release date.
	ReleaseDate string `json:"releaseDate,omitempty"`
	// Sequence is the display ordering index.
	Sequence int `json:"sequence"`
	// IsFree reports whether the module is free to preview.
	IsFree bool `json:"isFree"`
	// CreatedAt is when the module was created.
	CreatedAt string `json:"createdAt"`
	// Banner is the module banner image URL.
	Banner string `json:"banner"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

NutrorModule represents a module within a Nutror course.

**Campos:**

- `ID` (`int64`) — tag ``json:"id"``: ID is the module identifier.
- `CourseID` (`string`) — tag ``json:"courseId"``: CourseID is the owning course identifier.
- `Title` (`string`) — tag ``json:"title"``: Title is the module title.
- `DaysLocked` (`*int`) — tag ``json:"daysLocked,omitempty"``: DaysLocked is the optional number of days before the module unlocks.
- `IsDraft` (`bool`) — tag ``json:"isDraft"``: IsDraft reports whether the module is in draft mode.
- `AvailableDays` (`*int`) — tag ``json:"availableDays,omitempty"``: AvailableDays is the optional availability window in days.
- `ReleaseDate` (`string`) — tag ``json:"releaseDate,omitempty"``: ReleaseDate is the optional release date.
- `Sequence` (`int`) — tag ``json:"sequence"``: Sequence is the display ordering index.
- `IsFree` (`bool`) — tag ``json:"isFree"``: IsFree reports whether the module is free to preview.
- `CreatedAt` (`string`) — tag ``json:"createdAt"``: CreatedAt is when the module was created.
- `Banner` (`string`) — tag ``json:"banner"``: Banner is the module banner image URL.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API.

**Métodos:**

```go
func (v NutrorModule) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [NutrorModule] merged with any unknown fields preserved in Extra.

```go
func (v *NutrorModule) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [NutrorModule] and preserves unknown JSON keys in Extra.

#### `type NutrorMyEduzzAssociation` (struct)

```go
type NutrorMyEduzzAssociation struct {
	// ContentID is the MyEduzz content identifier.
	ContentID string `json:"contentId"`
	// Title is the MyEduzz product title.
	Title string `json:"title"`
}
```

NutrorMyEduzzAssociation links a Nutror course to a MyEduzz product/content.

**Campos:**

- `ContentID` (`string`) — tag ``json:"contentId"``: ContentID is the MyEduzz content identifier.
- `Title` (`string`) — tag ``json:"title"``: Title is the MyEduzz product title.

#### `type NutrorService` (struct)

```go
type NutrorService struct {
	// client is the owning Eduzz API client.
	client *Client
}
```

NutrorService provides access to Nutror member-area endpoints under
/nutror/v1.

**Métodos:**

```go
func (s *NutrorService) BlockEnrollment(ctx context.Context, enrollmentID string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `enrollmentID string`
- **Retornos:** `*Response`, `error`

BlockEnrollment blocks student access for an enrollment
(PUT /nutror/v1/enrollments/{id}/block).

This operation affects student access and is never retried automatically.

```go
func (s *NutrorService) CreateCommentAnswer(ctx context.Context, commentID string, in CreateNutrorAnswerInput) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `commentID string`, `in CreateNutrorAnswerInput`
- **Retornos:** `*Response`, `error`

CreateCommentAnswer posts an answer to a Nutror comment
(POST /nutror/v1/comments/{id}/answers).

This operation posts a public reply to a student and is never retried
automatically.

```go
func (s *NutrorService) DeleteAnswer(ctx context.Context, answerID string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `answerID string`
- **Retornos:** `*Response`, `error`

DeleteAnswer permanently deletes a Nutror comment answer
(DELETE /nutror/v1/answers/{id}).

This operation permanently deletes data and is never retried automatically.

```go
func (s *NutrorService) DeleteComment(ctx context.Context, id string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `*Response`, `error`

DeleteComment permanently deletes a Nutror comment
(DELETE /nutror/v1/comments/{id}).

This operation permanently deletes data and is never retried automatically.

```go
func (s *NutrorService) DeleteCourse(ctx context.Context, courseID string) (StatusMessage, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `courseID string`
- **Retornos:** `StatusMessage`, `*Response`, `error`

DeleteCourse permanently deletes a Nutror course
(DELETE /nutror/v1/courses/{courseId}).

This operation permanently deletes data and is never retried automatically.

```go
func (s *NutrorService) DeleteCourseModule(ctx context.Context, courseID, moduleID string) (StatusMessage, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `courseID string`, `moduleID string`
- **Retornos:** `StatusMessage`, `*Response`, `error`

DeleteCourseModule permanently deletes a Nutror course module
(DELETE /nutror/v1/courses/{courseId}/modules/{moduleId}).

This operation permanently deletes data and is never retried automatically.

```go
func (s *NutrorService) DeleteEnrollment(ctx context.Context, enrollmentID string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `enrollmentID string`
- **Retornos:** `*Response`, `error`

DeleteEnrollment removes a student enrollment
(DELETE /nutror/v1/enrollments/{id}).

This operation permanently deletes enrollment access and is never retried
automatically.

```go
func (s *NutrorService) DeleteStudent(ctx context.Context, id string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `*Response`, `error`

DeleteStudent permanently deletes a Nutror student
(DELETE /nutror/v1/students/{id}).

This operation permanently deletes data and is never retried automatically.

```go
func (s *NutrorService) ExtendEnrollmentAccess(ctx context.Context, enrollmentID string, in ExtendEnrollmentAccessInput) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `enrollmentID string`, `in ExtendEnrollmentAccessInput`
- **Retornos:** `*Response`, `error`

ExtendEnrollmentAccess extends the access deadline of an enrollment
(PUT /nutror/v1/enrollments/{id}/extend-access).

This operation affects student access and is never retried automatically.

```go
func (s *NutrorService) GetComment(ctx context.Context, id string) (NutrorComment, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `NutrorComment`, `*Response`, `error`

GetComment returns a single Nutror comment (GET /nutror/v1/comments/{id}).

```go
func (s *NutrorService) GetCourse(ctx context.Context, courseID string) (NutrorCourse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `courseID string`
- **Retornos:** `NutrorCourse`, `*Response`, `error`

GetCourse returns a single Nutror course (GET /nutror/v1/courses/{courseId}).

```go
func (s *NutrorService) GetCourseModule(ctx context.Context, courseID, moduleID string) (NutrorModule, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `courseID string`, `moduleID string`
- **Retornos:** `NutrorModule`, `*Response`, `error`

GetCourseModule returns a specific module of a Nutror course
(GET /nutror/v1/courses/{courseId}/modules/{moduleId}).

```go
func (s *NutrorService) GetLesson(ctx context.Context, lessonID string) (NutrorLesson, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `lessonID string`
- **Retornos:** `NutrorLesson`, `*Response`, `error`

GetLesson returns a Nutror lesson with its module and course metadata
(GET /nutror/v1/lessons/{lessonId}).

```go
func (s *NutrorService) GetStudent(ctx context.Context, id string) (NutrorStudent, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `NutrorStudent`, `*Response`, `error`

GetStudent returns a Nutror student profile by ID (GET /nutror/v1/students/{id}).

```go
func (s *NutrorService) ListCommentAnswers(ctx context.Context, commentID string, opts PageOptions) (Page[NutrorAnswer], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `commentID string`, `opts PageOptions`
- **Retornos:** `Page[NutrorAnswer]`, `*Response`, `error`

ListCommentAnswers lists answers to a Nutror comment
(GET /nutror/v1/comments/{id}/answers).

```go
func (s *NutrorService) ListComments(ctx context.Context, opts ListNutrorCommentsOptions) (Page[NutrorComment], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListNutrorCommentsOptions`
- **Retornos:** `Page[NutrorComment]`, `*Response`, `error`

ListComments lists Nutror lesson comments (GET /nutror/v1/comments).

```go
func (s *NutrorService) ListCourseModules(ctx context.Context, courseID string) ([]NutrorModule, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `courseID string`
- **Retornos:** `[]NutrorModule`, `*Response`, `error`

ListCourseModules lists all modules of a Nutror course
(GET /nutror/v1/courses/{courseId}/modules).

```go
func (s *NutrorService) ListCourses(ctx context.Context) ([]NutrorCourse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `[]NutrorCourse`, `*Response`, `error`

ListCourses lists all Nutror courses (GET /nutror/v1/courses).

```go
func (s *NutrorService) ListStudentEnrollments(ctx context.Context, studentID string, opts PageOptions) (Page[NutrorEnrollment], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `studentID string`, `opts PageOptions`
- **Retornos:** `Page[NutrorEnrollment]`, `*Response`, `error`

ListStudentEnrollments lists enrollments for a student
(GET /nutror/v1/students/{id}/enrollments).

```go
func (s *NutrorService) ListStudents(ctx context.Context, opts ListNutrorStudentsOptions) (Page[NutrorStudent], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListNutrorStudentsOptions`
- **Retornos:** `Page[NutrorStudent]`, `*Response`, `error`

ListStudents lists Nutror students (GET /nutror/v1/students).

```go
func (s *NutrorService) PatchComment(ctx context.Context, id string, in PatchNutrorCommentInput) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `in PatchNutrorCommentInput`
- **Retornos:** `*Response`, `error`

PatchComment updates flags on a Nutror comment (PATCH /nutror/v1/comments/{id}).

This operation mutates comment moderation state and is never retried automatically.

```go
func (s *NutrorService) ReleaseEnrollmentModules(ctx context.Context, enrollmentID string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `enrollmentID string`
- **Retornos:** `*Response`, `error`

ReleaseEnrollmentModules unlocks all course modules for an enrollment
(PUT /nutror/v1/enrollments/{id}/release-modules).

This operation affects student access and is never retried automatically.

```go
func (s *NutrorService) StudentsIter(ctx context.Context, opts ListNutrorStudentsOptions) iter.Seq2[NutrorStudent, error]
```

- **Parâmetros:** `ctx context.Context`, `opts ListNutrorStudentsOptions`
- **Retornos:** `iter.Seq2[NutrorStudent, error]`

StudentsIter returns an iterator over all Nutror students matching opts.

```go
func (s *NutrorService) UpdateCourse(ctx context.Context, courseID string, in UpdateNutrorCourseInput) (StatusMessage, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `courseID string`, `in UpdateNutrorCourseInput`
- **Retornos:** `StatusMessage`, `*Response`, `error`

UpdateCourse updates basic details of a Nutror course
(PUT /nutror/v1/courses/{courseId}).

This operation mutates course configuration and is never retried automatically.

```go
func (s *NutrorService) UpdateCourseAdvanced(ctx context.Context, courseID string, in UpdateNutrorCourseAdvancedInput) (StatusMessage, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `courseID string`, `in UpdateNutrorCourseAdvancedInput`
- **Retornos:** `StatusMessage`, `*Response`, `error`

UpdateCourseAdvanced updates advanced settings of a Nutror course
(PUT /nutror/v1/courses/{courseId}/advanced).

This operation mutates course configuration and is never retried automatically.

```go
func (s *NutrorService) UpdateCourseCustomization(ctx context.Context, courseID string, in UpdateNutrorCourseCustomizationInput) (StatusMessage, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `courseID string`, `in UpdateNutrorCourseCustomizationInput`
- **Retornos:** `StatusMessage`, `*Response`, `error`

UpdateCourseCustomization updates visual customization of a Nutror course
(PUT /nutror/v1/courses/{courseId}/customization).

This operation mutates course configuration and is never retried automatically.

```go
func (s *NutrorService) UpdateCourseModule(ctx context.Context, courseID, moduleID string, in UpdateNutrorModuleInput) (StatusMessage, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `courseID string`, `moduleID string`, `in UpdateNutrorModuleInput`
- **Retornos:** `StatusMessage`, `*Response`, `error`

UpdateCourseModule updates a Nutror course module
(PUT /nutror/v1/courses/{courseId}/modules/{moduleId}).

This operation mutates module settings and is never retried automatically.

#### `type NutrorStudent` (struct)

```go
type NutrorStudent struct {
	// ID is the student identifier.
	ID string `json:"id"`
	// Name is the student's full name.
	Name string `json:"name"`
	// Email is the student's email address.
	Email string `json:"email"`
	// Avatar is the student's avatar image URL.
	Avatar string `json:"avatar"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

NutrorStudent represents a student profile in Nutror.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the student identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the student's full name.
- `Email` (`string`) — tag ``json:"email"``: Email is the student's email address.
- `Avatar` (`string`) — tag ``json:"avatar"``: Avatar is the student's avatar image URL.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API.

**Métodos:**

```go
func (v NutrorStudent) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [NutrorStudent] merged with any unknown fields preserved in Extra.

```go
func (v *NutrorStudent) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [NutrorStudent] and preserves unknown JSON keys in Extra.

#### `type OAuthTokenResponse` (struct)

```go
type OAuthTokenResponse struct {
	// AccessToken is the issued bearer token wrapped in [Secret].
	AccessToken Secret `json:"access_token,omitzero"`
	// TokenType is the OAuth token type (typically "bearer").
	TokenType string `json:"token_type,omitempty"`
	// ExpiresIn is the token lifetime in seconds, if provided.
	ExpiresIn int64 `json:"expires_in,omitempty"`
	// Scope is the granted scope list, if provided.
	Scope string `json:"scope,omitempty"`
	// RefreshToken is returned by Eduzz for compatibility but documented as
	// unused; wrapped in [Secret] so it never leaks.
	RefreshToken Secret `json:"refresh_token,omitzero"`
	// AuthenticatedUserID is the authenticated Eduzz user ID when returned.
	AuthenticatedUserID string `json:"authenticated_userid,omitempty"`
	// Credential is the credential identifier returned by authorization_code
	// exchanges wrapped in [Secret].
	Credential Secret `json:"credential,omitzero"`
	// User holds the user object returned by client_credentials or
	// authorization_code exchanges, when present.
	User *OAuthTokenUser `json:"user,omitzero"`
}
```

OAuthTokenResponse represents the JSON payload returned by
POST https://accounts-api.eduzz.com/oauth/token.

**Campos:**

- `AccessToken` (`Secret`) — tag ``json:"access_token,omitzero"``: AccessToken is the issued bearer token wrapped in [Secret].
- `TokenType` (`string`) — tag ``json:"token_type,omitempty"``: TokenType is the OAuth token type (typically "bearer").
- `ExpiresIn` (`int64`) — tag ``json:"expires_in,omitempty"``: ExpiresIn is the token lifetime in seconds, if provided.
- `Scope` (`string`) — tag ``json:"scope,omitempty"``: Scope is the granted scope list, if provided.
- `RefreshToken` (`Secret`) — tag ``json:"refresh_token,omitzero"``: RefreshToken is returned by Eduzz for compatibility but documented as
- `AuthenticatedUserID` (`string`) — tag ``json:"authenticated_userid,omitempty"``: AuthenticatedUserID is the authenticated Eduzz user ID when returned.
- `Credential` (`Secret`) — tag ``json:"credential,omitzero"``: Credential is the credential identifier returned by authorization_code
- `User` (`*OAuthTokenUser`) — tag ``json:"user,omitzero"``: User holds the user object returned by client_credentials or

**Construtores:**

```go
func ExchangeCode(ctx context.Context, cfg ExchangeCodeConfig) (OAuthTokenResponse, error)
```

- **Parâmetros:** `ctx context.Context`, `cfg ExchangeCodeConfig`
- **Retornos:** `OAuthTokenResponse`, `error`

ExchangeCode exchanges an OAuth 2.0 authorization code for an access token at
POST https://accounts-api.eduzz.com/oauth/token. Because minting a new token
invalidates previous tokens for the same user/app, this call never retries
automatically.

**Métodos:**

```go
func (r OAuthTokenResponse) Token(now time.Time) Token
```

- **Parâmetros:** `now time.Time`
- **Retornos:** `Token`

Token converts r into a [Token] using now to compute [Token.Expiry] when
[OAuthTokenResponse.ExpiresIn] is positive.

#### `type OAuthTokenUser` (struct)

```go
type OAuthTokenUser struct {
	// ID is the Eduzz user identifier.
	ID string `json:"id"`
	// EduzzID is the legacy numeric or string Eduzz user ID when provided.
	EduzzID string `json:"eduzzId,omitempty"`
	// Name is the user display name.
	Name string `json:"name,omitempty"`
	// Email is the user email address.
	Email string `json:"email,omitempty"`
	// Picture is the user profile picture URL, if provided.
	Picture string `json:"picture,omitempty"`
}
```

OAuthTokenUser represents the user summary returned by the Eduzz OAuth 2.0
token endpoint.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the Eduzz user identifier.
- `EduzzID` (`string`) — tag ``json:"eduzzId,omitempty"``: EduzzID is the legacy numeric or string Eduzz user ID when provided.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the user display name.
- `Email` (`string`) — tag ``json:"email,omitempty"``: Email is the user email address.
- `Picture` (`string`) — tag ``json:"picture,omitempty"``: Picture is the user profile picture URL, if provided.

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

WithRetry configures the [RetryPolicy] used for transient failures.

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

WithUserAgent overrides the default User-Agent header ("eduzz-go/<Version>").

#### `type Page` (struct)

```go
type Page[T any] struct {
	// Pages is the total number of available pages.
	Pages int `json:"pages"`
	// Page is the current 1-based page number.
	Page int `json:"page"`
	// ItemsPerPage is the number of items requested per page.
	ItemsPerPage int `json:"itemsPerPage"`
	// TotalItems is the total number of matching items across all pages.
	TotalItems int `json:"totalItems"`
	// Items contains the resources returned in this page.
	Items []T `json:"items"`
}
```

Page holds a single page of items returned by a page-numbered Eduzz list
endpoint.

**Campos:**

- `Pages` (`int`) — tag ``json:"pages"``: Pages is the total number of available pages.
- `Page` (`int`) — tag ``json:"page"``: Page is the current 1-based page number.
- `ItemsPerPage` (`int`) — tag ``json:"itemsPerPage"``: ItemsPerPage is the number of items requested per page.
- `TotalItems` (`int`) — tag ``json:"totalItems"``: TotalItems is the total number of matching items across all pages.
- `Items` (`[]T`) — tag ``json:"items"``: Items contains the resources returned in this page.

#### `type PageOptions` (struct)

```go
type PageOptions struct {
	// Page is the 1-based page number to request. Zero uses the server default.
	Page int
	// ItemsPerPage is the maximum number of items per page. Zero uses the server
	// default.
	ItemsPerPage int
}
```

PageOptions configures 1-based page pagination for list endpoints.

**Campos:**

- `Page` (`int`): Page is the 1-based page number to request. Zero uses the server default.
- `ItemsPerPage` (`int`): ItemsPerPage is the maximum number of items per page. Zero uses the server

#### `type PatchNutrorCommentInput` (struct)

```go
type PatchNutrorCommentInput struct {
	// IsFixed sets or clears the pinned flag.
	IsFixed *bool `json:"isFixed,omitempty"`
	// IsApproved approves or rejects the comment.
	IsApproved *bool `json:"isApproved,omitempty"`
	// IsRead marks the comment read or unread.
	IsRead *bool `json:"isRead,omitempty"`
	// IsFavorite marks or unmarks the comment as favorite.
	IsFavorite *bool `json:"isFavorite,omitempty"`
}
```

PatchNutrorCommentInput is the request payload for PATCH /nutror/v1/comments/{id}.
Pointer fields allow sending explicit false values without ambiguity.

**Campos:**

- `IsFixed` (`*bool`) — tag ``json:"isFixed,omitempty"``: IsFixed sets or clears the pinned flag.
- `IsApproved` (`*bool`) — tag ``json:"isApproved,omitempty"``: IsApproved approves or rejects the comment.
- `IsRead` (`*bool`) — tag ``json:"isRead,omitempty"``: IsRead marks the comment read or unread.
- `IsFavorite` (`*bool`) — tag ``json:"isFavorite,omitempty"``: IsFavorite marks or unmarks the comment as favorite.

#### `type Product` (struct)

```go
type Product struct {
	// ID is the product identifier.
	ID string `json:"id"`
	// Name is the product name.
	Name string `json:"name"`
	// Description is the product description.
	Description string `json:"description"`
	// ProducerID is the owning producer identifier.
	ProducerID string `json:"producerId"`
	// Type is the product category ("digital", "physical", "service", "ticket", "ecommerce", "package", "project").
	Type string `json:"type"`
	// Status is the product status ("active" or "inactive").
	Status string `json:"status"`
	// Author is the product author name.
	Author string `json:"author"`
	// Moderation is the moderation status ("new", "approved", "pending", "refused").
	Moderation string `json:"moderation"`
	// CreatedAt is when the product was created.
	CreatedAt string `json:"createdAt"`
	// UpdatedAt is when the product was last updated.
	UpdatedAt string `json:"updatedAt"`
	// Payment holds pricing and enabled payment methods.
	Payment ProductPayment `json:"payment"`
	// ImageURL is the product cover image URL.
	ImageURL string `json:"imageUrl"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Product is the central MyEduzz product type returned by ListProducts and GetProduct.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the product identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the product name.
- `Description` (`string`) — tag ``json:"description"``: Description is the product description.
- `ProducerID` (`string`) — tag ``json:"producerId"``: ProducerID is the owning producer identifier.
- `Type` (`string`) — tag ``json:"type"``: Type is the product category ("digital", "physical", "service", "ticket", "ecommerce", "package", "project").
- `Status` (`string`) — tag ``json:"status"``: Status is the product status ("active" or "inactive").
- `Author` (`string`) — tag ``json:"author"``: Author is the product author name.
- `Moderation` (`string`) — tag ``json:"moderation"``: Moderation is the moderation status ("new", "approved", "pending", "refused").
- `CreatedAt` (`string`) — tag ``json:"createdAt"``: CreatedAt is when the product was created.
- `UpdatedAt` (`string`) — tag ``json:"updatedAt"``: UpdatedAt is when the product was last updated.
- `Payment` (`ProductPayment`) — tag ``json:"payment"``: Payment holds pricing and enabled payment methods.
- `ImageURL` (`string`) — tag ``json:"imageUrl"``: ImageURL is the product cover image URL.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API.

**Métodos:**

```go
func (v Product) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [Product] merged with any unknown fields preserved in Extra.

```go
func (v *Product) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [Product] and preserves unknown JSON keys in Extra.

#### `type ProductCampaign` (struct)

```go
type ProductCampaign struct {
	// ID is the campaign identifier.
	ID string `json:"id"`
	// Key is the public campaign key.
	Key string `json:"key"`
	// Title is the campaign title.
	Title string `json:"title"`
	// URL is the campaign destination URL.
	URL string `json:"url"`
	// ResultPerClick holds click conversion stats.
	ResultPerClick CampaignClickResult `json:"resultPerClick"`
	// IsInfinityFunnel reports whether infinite funnel tracking is active.
	IsInfinityFunnel bool `json:"isInfinityFunnel"`
	// IsActive reports whether the campaign is active.
	IsActive bool `json:"isActive"`
	// CreatedAt is when the campaign was created.
	CreatedAt string `json:"createdAt"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ProductCampaign represents a promotional campaign for a product
(GET /myeduzz/v1/products/{id}/campaigns).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the campaign identifier.
- `Key` (`string`) — tag ``json:"key"``: Key is the public campaign key.
- `Title` (`string`) — tag ``json:"title"``: Title is the campaign title.
- `URL` (`string`) — tag ``json:"url"``: URL is the campaign destination URL.
- `ResultPerClick` (`CampaignClickResult`) — tag ``json:"resultPerClick"``: ResultPerClick holds click conversion stats.
- `IsInfinityFunnel` (`bool`) — tag ``json:"isInfinityFunnel"``: IsInfinityFunnel reports whether infinite funnel tracking is active.
- `IsActive` (`bool`) — tag ``json:"isActive"``: IsActive reports whether the campaign is active.
- `CreatedAt` (`string`) — tag ``json:"createdAt"``: CreatedAt is when the campaign was created.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API.

**Métodos:**

```go
func (v ProductCampaign) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [ProductCampaign] merged with any unknown fields preserved in Extra.

```go
func (v *ProductCampaign) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [ProductCampaign] and preserves unknown JSON keys in Extra.

#### `type ProductCoupon` (struct)

```go
type ProductCoupon struct {
	// Code is the coupon code.
	Code string `json:"code"`
	// Description is the coupon description.
	Description string `json:"description"`
	// Value is the exact discount value or percentage.
	Value Decimal `json:"value"`
	// Type is the discount kind ("value" or "percentage").
	Type string `json:"type"`
	// Quantity is the remaining coupon quantity.
	Quantity int `json:"quantity"`
	// LimitDate is the optional expiration timestamp.
	LimitDate string `json:"limitDate,omitempty"`
	// Products lists the products covered by the coupon.
	Products []CouponProduct `json:"products"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ProductCoupon represents a discount coupon returned by
GET /myeduzz/v1/products/coupons.

**Campos:**

- `Code` (`string`) — tag ``json:"code"``: Code is the coupon code.
- `Description` (`string`) — tag ``json:"description"``: Description is the coupon description.
- `Value` (`Decimal`) — tag ``json:"value"``: Value is the exact discount value or percentage.
- `Type` (`string`) — tag ``json:"type"``: Type is the discount kind ("value" or "percentage").
- `Quantity` (`int`) — tag ``json:"quantity"``: Quantity is the remaining coupon quantity.
- `LimitDate` (`string`) — tag ``json:"limitDate,omitempty"``: LimitDate is the optional expiration timestamp.
- `Products` (`[]CouponProduct`) — tag ``json:"products"``: Products lists the products covered by the coupon.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API.

**Métodos:**

```go
func (v ProductCoupon) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [ProductCoupon] merged with any unknown fields preserved in Extra.

```go
func (v *ProductCoupon) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [ProductCoupon] and preserves unknown JSON keys in Extra.

#### `type ProductOffer` (struct)

```go
type ProductOffer struct {
	// ID is the offer identifier.
	ID string `json:"id"`
	// IsDefault reports whether this is the default offer.
	IsDefault bool `json:"isDefault"`
	// Name is the offer display name.
	Name string `json:"name"`
	// IsVisibleToAffiliates reports whether affiliates can promote this offer.
	IsVisibleToAffiliates bool `json:"isVisibleToAffiliates"`
	// CheckoutURL is the checkout link for this offer.
	CheckoutURL string `json:"checkoutUrl"`
	// DefaultPrice is the default offer price.
	DefaultPrice Money `json:"defaultPrice"`
	// Prices lists prices in available currencies.
	Prices []Money `json:"prices"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ProductOffer represents an offer for a product
(GET /myeduzz/v1/products/{id}/offers).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the offer identifier.
- `IsDefault` (`bool`) — tag ``json:"isDefault"``: IsDefault reports whether this is the default offer.
- `Name` (`string`) — tag ``json:"name"``: Name is the offer display name.
- `IsVisibleToAffiliates` (`bool`) — tag ``json:"isVisibleToAffiliates"``: IsVisibleToAffiliates reports whether affiliates can promote this offer.
- `CheckoutURL` (`string`) — tag ``json:"checkoutUrl"``: CheckoutURL is the checkout link for this offer.
- `DefaultPrice` (`Money`) — tag ``json:"defaultPrice"``: DefaultPrice is the default offer price.
- `Prices` (`[]Money`) — tag ``json:"prices"``: Prices lists prices in available currencies.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API.

**Métodos:**

```go
func (v ProductOffer) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [ProductOffer] merged with any unknown fields preserved in Extra.

```go
func (v *ProductOffer) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [ProductOffer] and preserves unknown JSON keys in Extra.

#### `type ProductPartner` (struct)

```go
type ProductPartner struct {
	// ID is the partner identifier.
	ID string `json:"id"`
	// Name is the partner name.
	Name string `json:"name"`
	// Email is the partner email.
	Email string `json:"email"`
	// Commission holds commission configuration.
	Commission ProductPartnerCommission `json:"commission"`
	// Permission holds partner access flags.
	Permission ProductPartnerPermission `json:"permission"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ProductPartner represents a co-producer/partner on a product
(GET /myeduzz/v1/products/{id}/partners).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the partner identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the partner name.
- `Email` (`string`) — tag ``json:"email"``: Email is the partner email.
- `Commission` (`ProductPartnerCommission`) — tag ``json:"commission"``: Commission holds commission configuration.
- `Permission` (`ProductPartnerPermission`) — tag ``json:"permission"``: Permission holds partner access flags.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API.

**Métodos:**

```go
func (v ProductPartner) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [ProductPartner] merged with any unknown fields preserved in Extra.

```go
func (v *ProductPartner) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [ProductPartner] and preserves unknown JSON keys in Extra.

#### `type ProductPartnerCommission` (struct)

```go
type ProductPartnerCommission struct {
	// Type is the commission model ("percentage" or "value").
	Type string `json:"type"`
	// Value is the exact commission percentage or fixed amount.
	Value Decimal `json:"value"`
	// OnlyByAffiliate reports whether commission applies only to affiliate sales.
	OnlyByAffiliate bool `json:"onlyByAffiliate"`
}
```

ProductPartnerCommission describes commission terms for a [ProductPartner].

**Campos:**

- `Type` (`string`) — tag ``json:"type"``: Type is the commission model ("percentage" or "value").
- `Value` (`Decimal`) — tag ``json:"value"``: Value is the exact commission percentage or fixed amount.
- `OnlyByAffiliate` (`bool`) — tag ``json:"onlyByAffiliate"``: OnlyByAffiliate reports whether commission applies only to affiliate sales.

#### `type ProductPartnerPermission` (struct)

```go
type ProductPartnerPermission struct {
	// CanManageAffiliates reports whether the partner can manage affiliates.
	CanManageAffiliates bool `json:"canManageAffiliates"`
	// CanRefund reports whether the partner can issue refunds.
	CanRefund bool `json:"canRefund"`
	// CanViewCustomerData reports whether the partner can view buyer details.
	CanViewCustomerData bool `json:"canViewCustomerData"`
}
```

ProductPartnerPermission describes permissions granted to a [ProductPartner].

**Campos:**

- `CanManageAffiliates` (`bool`) — tag ``json:"canManageAffiliates"``: CanManageAffiliates reports whether the partner can manage affiliates.
- `CanRefund` (`bool`) — tag ``json:"canRefund"``: CanRefund reports whether the partner can issue refunds.
- `CanViewCustomerData` (`bool`) — tag ``json:"canViewCustomerData"``: CanViewCustomerData reports whether the partner can view buyer details.

#### `type ProductPayment` (struct)

```go
type ProductPayment struct {
	// Type is the billing model ("oneTime", "subscription", "free", "open").
	Type string `json:"type"`
	// Price is the base product price.
	Price Money `json:"price"`
	// Methods lists enabled payment methods.
	Methods ProductPaymentMethods `json:"methods"`
}
```

ProductPayment describes pricing and payment configuration of a [Product].

**Campos:**

- `Type` (`string`) — tag ``json:"type"``: Type is the billing model ("oneTime", "subscription", "free", "open").
- `Price` (`Money`) — tag ``json:"price"``: Price is the base product price.
- `Methods` (`ProductPaymentMethods`) — tag ``json:"methods"``: Methods lists enabled payment methods.

#### `type ProductPaymentMethods` (struct)

```go
type ProductPaymentMethods struct {
	// Bankslip reports whether bankslip (boleto) is enabled.
	Bankslip bool `json:"bankslip"`
	// Pix reports whether Pix is enabled.
	Pix bool `json:"pix"`
	// Card reports whether credit card is enabled.
	Card bool `json:"card"`
	// MultipleCards reports whether split multi-card payment is enabled.
	MultipleCards bool `json:"multipleCards"`
}
```

ProductPaymentMethods indicates which payment methods are enabled on a [Product].

**Campos:**

- `Bankslip` (`bool`) — tag ``json:"bankslip"``: Bankslip reports whether bankslip (boleto) is enabled.
- `Pix` (`bool`) — tag ``json:"pix"``: Pix reports whether Pix is enabled.
- `Card` (`bool`) — tag ``json:"card"``: Card reports whether credit card is enabled.
- `MultipleCards` (`bool`) — tag ``json:"multipleCards"``: MultipleCards reports whether split multi-card payment is enabled.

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

#### `type ReplaceAlpaclassCertificateInput` (struct)

```go
type ReplaceAlpaclassCertificateInput struct {
	// URL is the external certificate URL replacing the default certificate.
	URL string `json:"url"`
}
```

ReplaceAlpaclassCertificateInput is the request payload for
POST /alpaclass/v1/producer/teams/{teamSlug}/enrollments/{enrollmentId}/certificate.

**Campos:**

- `URL` (`string`) — tag ``json:"url"``: URL is the external certificate URL replacing the default certificate.

#### `type ResendTicketEmailInput` (struct)

```go
type ResendTicketEmailInput struct {
	// UserEmail is the participant's email address.
	UserEmail string `json:"userEmail"`
	// EventID is the event UUID.
	EventID string `json:"eventId"`
}
```

ResendTicketEmailInput is the request payload for
POST /blinket/v1/attendance-list/resend-ticket-email.

**Campos:**

- `UserEmail` (`string`) — tag ``json:"userEmail"``: UserEmail is the participant's email address.
- `EventID` (`string`) — tag ``json:"eventId"``: EventID is the event UUID.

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

Response holds metadata returned by an HTTP call to the Eduzz API.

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

#### `type SafeVideoEncoded` (struct)

```go
type SafeVideoEncoded struct {
	// Format is the container or streaming format.
	Format string `json:"format"`
	// Codec is the video codec.
	Codec string `json:"codec"`
	// Size is the encoded size in bytes.
	Size int64 `json:"size"`
	// Resolutions lists the available output resolutions.
	Resolutions []SafeVideoResolution `json:"resolutions"`
}
```

SafeVideoEncoded describes one encoded rendition of a [SafeVideoMedia].

**Campos:**

- `Format` (`string`) — tag ``json:"format"``: Format is the container or streaming format.
- `Codec` (`string`) — tag ``json:"codec"``: Codec is the video codec.
- `Size` (`int64`) — tag ``json:"size"``: Size is the encoded size in bytes.
- `Resolutions` (`[]SafeVideoResolution`) — tag ``json:"resolutions"``: Resolutions lists the available output resolutions.

#### `type SafeVideoLink` (struct)

```go
type SafeVideoLink struct {
	// Link is the embed URL.
	Link string `json:"link"`
}
```

SafeVideoLink represents an embed link returned by SafeVideo embed and
domain endpoints.

**Campos:**

- `Link` (`string`) — tag ``json:"link"``: Link is the embed URL.

#### `type SafeVideoMedia` (struct)

```go
type SafeVideoMedia struct {
	// ID is the media identifier.
	ID string `json:"id"`
	// Key is the media UUID key.
	Key string `json:"key"`
	// UserID is the owning user identifier (returned by GetMedia).
	UserID string `json:"userId,omitempty"`
	// UserEmail is the owning user email (returned by GetMedia).
	UserEmail string `json:"userEmail,omitempty"`
	// Title is the media title.
	Title string `json:"title"`
	// Filename is the original filename (returned by GetMedia).
	Filename string `json:"filename,omitempty"`
	// Status is the encoding/processing status.
	Status string `json:"status"`
	// Duration is the media duration in seconds.
	Duration int `json:"duration"`
	// Order is the display order (returned by GetMedia).
	Order int `json:"order,omitempty"`
	// Tags lists media tags (returned by GetMedia).
	Tags []string `json:"tags,omitempty"`
	// Storage identifies the storage backend (returned by GetMedia).
	Storage string `json:"storage,omitempty"`
	// DeletedAt is the deletion timestamp, if soft-deleted.
	DeletedAt string `json:"deletedAt,omitempty"`
	// Description is the media description (returned by GetMedia).
	Description string `json:"description,omitempty"`
	// CreatedAt is when the media was created.
	CreatedAt string `json:"createdAt"`
	// UpdatedAt is when the media was last updated.
	UpdatedAt string `json:"updatedAt"`
	// Thumbnail is the thumbnail image URL (returned by ListMedias).
	Thumbnail string `json:"thumbnail,omitempty"`
	// Source holds original upload metadata (returned by GetMedia).
	Source *SafeVideoSource `json:"source,omitzero"`
	// Encoded lists encoded renditions (returned by GetMedia).
	Encoded []SafeVideoEncoded `json:"encoded,omitempty"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

SafeVideoMedia is the central SafeVideo media type returned by ListMedias
and GetMedia.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the media identifier.
- `Key` (`string`) — tag ``json:"key"``: Key is the media UUID key.
- `UserID` (`string`) — tag ``json:"userId,omitempty"``: UserID is the owning user identifier (returned by GetMedia).
- `UserEmail` (`string`) — tag ``json:"userEmail,omitempty"``: UserEmail is the owning user email (returned by GetMedia).
- `Title` (`string`) — tag ``json:"title"``: Title is the media title.
- `Filename` (`string`) — tag ``json:"filename,omitempty"``: Filename is the original filename (returned by GetMedia).
- `Status` (`string`) — tag ``json:"status"``: Status is the encoding/processing status.
- `Duration` (`int`) — tag ``json:"duration"``: Duration is the media duration in seconds.
- `Order` (`int`) — tag ``json:"order,omitempty"``: Order is the display order (returned by GetMedia).
- `Tags` (`[]string`) — tag ``json:"tags,omitempty"``: Tags lists media tags (returned by GetMedia).
- `Storage` (`string`) — tag ``json:"storage,omitempty"``: Storage identifies the storage backend (returned by GetMedia).
- `DeletedAt` (`string`) — tag ``json:"deletedAt,omitempty"``: DeletedAt is the deletion timestamp, if soft-deleted.
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description is the media description (returned by GetMedia).
- `CreatedAt` (`string`) — tag ``json:"createdAt"``: CreatedAt is when the media was created.
- `UpdatedAt` (`string`) — tag ``json:"updatedAt"``: UpdatedAt is when the media was last updated.
- `Thumbnail` (`string`) — tag ``json:"thumbnail,omitempty"``: Thumbnail is the thumbnail image URL (returned by ListMedias).
- `Source` (`*SafeVideoSource`) — tag ``json:"source,omitzero"``: Source holds original upload metadata (returned by GetMedia).
- `Encoded` (`[]SafeVideoEncoded`) — tag ``json:"encoded,omitempty"``: Encoded lists encoded renditions (returned by GetMedia).
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API.

**Métodos:**

```go
func (v SafeVideoMedia) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [SafeVideoMedia] merged with any unknown fields preserved in Extra.

```go
func (v *SafeVideoMedia) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [SafeVideoMedia] and preserves unknown JSON keys in Extra.

#### `type SafeVideoResolution` (struct)

```go
type SafeVideoResolution struct {
	// Width is the output width in pixels.
	Width int `json:"width"`
	// Height is the output height in pixels.
	Height int `json:"height"`
}
```

SafeVideoResolution describes one encoded video resolution.

**Campos:**

- `Width` (`int`) — tag ``json:"width"``: Width is the output width in pixels.
- `Height` (`int`) — tag ``json:"height"``: Height is the output height in pixels.

#### `type SafeVideoService` (struct)

```go
type SafeVideoService struct {
	// client is the owning Eduzz API client.
	client *Client
}
```

SafeVideoService provides access to SafeVideo media endpoints under
/safevideo/v1.

**Métodos:**

```go
func (s *SafeVideoService) DeleteMedia(ctx context.Context, id string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `*Response`, `error`

DeleteMedia deletes a media by ID (DELETE /safevideo/v1/medias/{id}).

This operation permanently deletes data and is never retried automatically.

```go
func (s *SafeVideoService) DeleteMediaDomains(ctx context.Context, id string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `*Response`, `error`

DeleteMediaDomains removes allowed domain restrictions for a media
(DELETE /safevideo/v1/medias/{id}/domains).

This operation permanently deletes domain restrictions and is never retried
automatically.

```go
func (s *SafeVideoService) GetMedia(ctx context.Context, id string) (SafeVideoMedia, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `SafeVideoMedia`, `*Response`, `error`

GetMedia returns details for a single media (GET /safevideo/v1/medias/{id}).

```go
func (s *SafeVideoService) GetMediaEmbed(ctx context.Context, id string) (SafeVideoLink, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `SafeVideoLink`, `*Response`, `error`

GetMediaEmbed returns the embed link for a media
(GET /safevideo/v1/medias/{id}/embed).

```go
func (s *SafeVideoService) ListMedias(ctx context.Context, opts ListSafeVideoMediasOptions) ([]SafeVideoMedia, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListSafeVideoMediasOptions`
- **Retornos:** `[]SafeVideoMedia`, `*Response`, `error`

ListMedias lists producer medias (GET /safevideo/v1/medias).

```go
func (s *SafeVideoService) SetMediaDomains(ctx context.Context, id string, in SetSafeVideoDomainsInput) (SafeVideoLink, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `in SetSafeVideoDomainsInput`
- **Retornos:** `SafeVideoLink`, `*Response`, `error`

SetMediaDomains configures the allowed embed domains for a media
(PUT /safevideo/v1/medias/{id}/domains).

This operation mutates access restrictions and is never retried automatically.

```go
func (s *SafeVideoService) UpdateMedia(ctx context.Context, id string, in UpdateSafeVideoMediaInput) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `in UpdateSafeVideoMediaInput`
- **Retornos:** `*Response`, `error`

UpdateMedia updates a media's title and description
(PUT /safevideo/v1/medias/{id}).

This operation mutates media metadata and is never retried automatically.

#### `type SafeVideoSource` (struct)

```go
type SafeVideoSource struct {
	// Filename is the uploaded file name.
	Filename string `json:"filename"`
	// Size is the file size in bytes.
	Size int64 `json:"size"`
	// Width is the video width in pixels.
	Width int `json:"width"`
	// Height is the video height in pixels.
	Height int `json:"height"`
}
```

SafeVideoSource describes the original uploaded file of a [SafeVideoMedia].

**Campos:**

- `Filename` (`string`) — tag ``json:"filename"``: Filename is the uploaded file name.
- `Size` (`int64`) — tag ``json:"size"``: Size is the file size in bytes.
- `Width` (`int`) — tag ``json:"width"``: Width is the video width in pixels.
- `Height` (`int`) — tag ``json:"height"``: Height is the video height in pixels.

#### `type Sale` (struct)

```go
type Sale struct {
	// ID is the sale identifier.
	ID string `json:"id"`
	// ContractID is the subscription contract identifier, if applicable.
	ContractID string `json:"contractId,omitempty"`
	// Status is the current sale status.
	Status SaleStatus `json:"status"`
	// GrossGain is the producer gross gain.
	GrossGain Money `json:"grossGain"`
	// NetGain is the producer net gain.
	NetGain Money `json:"netGain"`
	// PartnersGain is the total partners gain.
	PartnersGain Money `json:"partnersGain"`
	// AffiliatesGain is the total affiliates gain.
	AffiliatesGain Money `json:"affiliatesGain"`
	// Fee is the platform fee, if present.
	Fee *Money `json:"fee,omitzero"`
	// Total is the total amount charged to the buyer.
	Total Money `json:"total"`
	// TotalInterest is the installment interest amount.
	TotalInterest Money `json:"totalInterest"`
	// Installments is the number of payment installments.
	Installments int `json:"installments"`
	// AlumyFee is the Alumy fee, if present.
	AlumyFee *Money `json:"alumyFee,omitzero"`
	// InstallmentSettlementFee is the installment settlement fee, if present.
	InstallmentSettlementFee *Money `json:"installmentSettlementFee,omitzero"`
	// Others holds other miscellaneous monetary amounts.
	Others Money `json:"others"`
	// Currency is the sale currency code.
	Currency string `json:"currency"`
	// Locale is the buyer locale.
	Locale string `json:"locale"`
	// DueDate is the invoice due timestamp.
	DueDate string `json:"dueDate"`
	// PaidAt is the payment confirmation timestamp, if paid.
	PaidAt string `json:"paidAt,omitempty"`
	// CreditDate is the date funds become available, if applicable.
	CreditDate string `json:"creditDate,omitempty"`
	// IsInfiniteFunnel reports whether the sale came from an infinite funnel.
	IsInfiniteFunnel bool `json:"isInfiniteFunnel"`
	// RecoveringStatus is the recovery workflow status ("inactive", "active", "canceled").
	RecoveringStatus string `json:"recoveringStatus"`
	// Tracker is the primary custom tracker parameter.
	Tracker string `json:"tracker,omitempty"`
	// Tracker2 is the second custom tracker parameter.
	Tracker2 string `json:"tracker2,omitempty"`
	// Tracker3 is the third custom tracker parameter.
	Tracker3 string `json:"tracker3,omitempty"`
	// CreatedAt is the sale creation timestamp.
	CreatedAt string `json:"createdAt"`
	// UpdatedAt is the sale last-update timestamp.
	UpdatedAt string `json:"updatedAt"`
	// Payment contains payment method details.
	Payment SalePayment `json:"payment"`
	// Product describes the purchased product.
	Product SaleProduct `json:"product"`
	// Refund holds refund details when refunded.
	Refund *SaleRefund `json:"refund,omitzero"`
	// Affiliate is the primary affiliate reference, if any.
	Affiliate *SalePartyRef `json:"affiliate,omitzero"`
	// Recipient describes the order recipient.
	Recipient SalePerson `json:"recipient"`
	// Buyer describes the buyer.
	Buyer SalePerson `json:"buyer"`
	// Producer identifies the product producer.
	Producer SalePartyRef `json:"producer"`
	// Affiliates lists all affiliates sharing commission (returned by GetSale).
	Affiliates []SaleCommissionParty `json:"affiliates,omitempty"`
	// Partners lists all co-producers sharing commission (returned by GetSale).
	Partners []SaleCommissionParty `json:"partners,omitempty"`
	// Items lists individual line items (returned by GetSale).
	Items []SaleLineItem `json:"items,omitempty"`
	// Offer holds offer metadata.
	Offer SaleOffer `json:"offer"`
	// UTM holds marketing attribution parameters.
	UTM *SaleUTM `json:"utm,omitzero"`
	// OrderBump holds order bump relationship flags.
	OrderBump SaleOrderBump `json:"orderBump"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Sale is the central MyEduzz sale type used by both ListSales and GetSale.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the sale identifier.
- `ContractID` (`string`) — tag ``json:"contractId,omitempty"``: ContractID is the subscription contract identifier, if applicable.
- `Status` (`SaleStatus`) — tag ``json:"status"``: Status is the current sale status.
- `GrossGain` (`Money`) — tag ``json:"grossGain"``: GrossGain is the producer gross gain.
- `NetGain` (`Money`) — tag ``json:"netGain"``: NetGain is the producer net gain.
- `PartnersGain` (`Money`) — tag ``json:"partnersGain"``: PartnersGain is the total partners gain.
- `AffiliatesGain` (`Money`) — tag ``json:"affiliatesGain"``: AffiliatesGain is the total affiliates gain.
- `Fee` (`*Money`) — tag ``json:"fee,omitzero"``: Fee is the platform fee, if present.
- `Total` (`Money`) — tag ``json:"total"``: Total is the total amount charged to the buyer.
- `TotalInterest` (`Money`) — tag ``json:"totalInterest"``: TotalInterest is the installment interest amount.
- `Installments` (`int`) — tag ``json:"installments"``: Installments is the number of payment installments.
- `AlumyFee` (`*Money`) — tag ``json:"alumyFee,omitzero"``: AlumyFee is the Alumy fee, if present.
- `InstallmentSettlementFee` (`*Money`) — tag ``json:"installmentSettlementFee,omitzero"``: InstallmentSettlementFee is the installment settlement fee, if present.
- `Others` (`Money`) — tag ``json:"others"``: Others holds other miscellaneous monetary amounts.
- `Currency` (`string`) — tag ``json:"currency"``: Currency is the sale currency code.
- `Locale` (`string`) — tag ``json:"locale"``: Locale is the buyer locale.
- `DueDate` (`string`) — tag ``json:"dueDate"``: DueDate is the invoice due timestamp.
- `PaidAt` (`string`) — tag ``json:"paidAt,omitempty"``: PaidAt is the payment confirmation timestamp, if paid.
- `CreditDate` (`string`) — tag ``json:"creditDate,omitempty"``: CreditDate is the date funds become available, if applicable.
- `IsInfiniteFunnel` (`bool`) — tag ``json:"isInfiniteFunnel"``: IsInfiniteFunnel reports whether the sale came from an infinite funnel.
- `RecoveringStatus` (`string`) — tag ``json:"recoveringStatus"``: RecoveringStatus is the recovery workflow status ("inactive", "active", "canceled").
- `Tracker` (`string`) — tag ``json:"tracker,omitempty"``: Tracker is the primary custom tracker parameter.
- `Tracker2` (`string`) — tag ``json:"tracker2,omitempty"``: Tracker2 is the second custom tracker parameter.
- `Tracker3` (`string`) — tag ``json:"tracker3,omitempty"``: Tracker3 is the third custom tracker parameter.
- `CreatedAt` (`string`) — tag ``json:"createdAt"``: CreatedAt is the sale creation timestamp.
- `UpdatedAt` (`string`) — tag ``json:"updatedAt"``: UpdatedAt is the sale last-update timestamp.
- `Payment` (`SalePayment`) — tag ``json:"payment"``: Payment contains payment method details.
- `Product` (`SaleProduct`) — tag ``json:"product"``: Product describes the purchased product.
- `Refund` (`*SaleRefund`) — tag ``json:"refund,omitzero"``: Refund holds refund details when refunded.
- `Affiliate` (`*SalePartyRef`) — tag ``json:"affiliate,omitzero"``: Affiliate is the primary affiliate reference, if any.
- `Recipient` (`SalePerson`) — tag ``json:"recipient"``: Recipient describes the order recipient.
- `Buyer` (`SalePerson`) — tag ``json:"buyer"``: Buyer describes the buyer.
- `Producer` (`SalePartyRef`) — tag ``json:"producer"``: Producer identifies the product producer.
- `Affiliates` (`[]SaleCommissionParty`) — tag ``json:"affiliates,omitempty"``: Affiliates lists all affiliates sharing commission (returned by GetSale).
- `Partners` (`[]SaleCommissionParty`) — tag ``json:"partners,omitempty"``: Partners lists all co-producers sharing commission (returned by GetSale).
- `Items` (`[]SaleLineItem`) — tag ``json:"items,omitempty"``: Items lists individual line items (returned by GetSale).
- `Offer` (`SaleOffer`) — tag ``json:"offer"``: Offer holds offer metadata.
- `UTM` (`*SaleUTM`) — tag ``json:"utm,omitzero"``: UTM holds marketing attribution parameters.
- `OrderBump` (`SaleOrderBump`) — tag ``json:"orderBump"``: OrderBump holds order bump relationship flags.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API.

**Métodos:**

```go
func (v Sale) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [Sale] merged with any unknown fields preserved in Extra.

```go
func (v *Sale) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [Sale] and preserves unknown JSON keys in Extra.

#### `type SaleAddress` (struct)

```go
type SaleAddress struct {
	// ZipCode is the postal code.
	ZipCode string `json:"zipCode"`
	// Street is the street name.
	Street string `json:"street"`
	// Number is the street number, if provided.
	Number string `json:"number,omitempty"`
	// Complement is the address complement, if provided.
	Complement string `json:"complement,omitempty"`
	// Neighborhood is the neighborhood or district.
	Neighborhood string `json:"neighborhood"`
	// City is the city name.
	City string `json:"city"`
	// State is the state code or name.
	State string `json:"state"`
}
```

SaleAddress describes a buyer address on a detailed [Sale].

**Campos:**

- `ZipCode` (`string`) — tag ``json:"zipCode"``: ZipCode is the postal code.
- `Street` (`string`) — tag ``json:"street"``: Street is the street name.
- `Number` (`string`) — tag ``json:"number,omitempty"``: Number is the street number, if provided.
- `Complement` (`string`) — tag ``json:"complement,omitempty"``: Complement is the address complement, if provided.
- `Neighborhood` (`string`) — tag ``json:"neighborhood"``: Neighborhood is the neighborhood or district.
- `City` (`string`) — tag ``json:"city"``: City is the city name.
- `State` (`string`) — tag ``json:"state"``: State is the state code or name.

#### `type SaleCommissionParty` (struct)

```go
type SaleCommissionParty struct {
	// ID is the party identifier.
	ID string `json:"id"`
	// Name is the party name.
	Name string `json:"name"`
	// Email is the party email.
	Email string `json:"email"`
	// NetGain is the party's net commission amount.
	NetGain Money `json:"netGain"`
}
```

SaleCommissionParty describes an affiliate or partner entry in a detailed [Sale].

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the party identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the party name.
- `Email` (`string`) — tag ``json:"email"``: Email is the party email.
- `NetGain` (`Money`) — tag ``json:"netGain"``: NetGain is the party's net commission amount.

#### `type SaleLineItem` (struct)

```go
type SaleLineItem struct {
	// ID is the line item identifier.
	ID string `json:"id"`
	// ProductID is the associated product identifier.
	ProductID string `json:"productId"`
	// Description is the item description.
	Description string `json:"description"`
	// UnitValue is the unit price.
	UnitValue Money `json:"unitValue"`
	// Quantity is the purchased quantity.
	Quantity int `json:"quantity"`
	// Value is the total line item value.
	Value Money `json:"value"`
	// Discount is the optional discount applied to this item.
	Discount *Money `json:"discount,omitzero"`
	// FreightType is the shipping method for physical goods, if any.
	FreightType string `json:"freightType,omitempty"`
	// FreightDeadline is the shipping deadline description, if any.
	FreightDeadline string `json:"freightDeadline,omitempty"`
	// TrackingCode is the shipment tracking code, if any.
	TrackingCode string `json:"trackingCode,omitempty"`
}
```

SaleLineItem describes an individual item inside a detailed [Sale].

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the line item identifier.
- `ProductID` (`string`) — tag ``json:"productId"``: ProductID is the associated product identifier.
- `Description` (`string`) — tag ``json:"description"``: Description is the item description.
- `UnitValue` (`Money`) — tag ``json:"unitValue"``: UnitValue is the unit price.
- `Quantity` (`int`) — tag ``json:"quantity"``: Quantity is the purchased quantity.
- `Value` (`Money`) — tag ``json:"value"``: Value is the total line item value.
- `Discount` (`*Money`) — tag ``json:"discount,omitzero"``: Discount is the optional discount applied to this item.
- `FreightType` (`string`) — tag ``json:"freightType,omitempty"``: FreightType is the shipping method for physical goods, if any.
- `FreightDeadline` (`string`) — tag ``json:"freightDeadline,omitempty"``: FreightDeadline is the shipping deadline description, if any.
- `TrackingCode` (`string`) — tag ``json:"trackingCode,omitempty"``: TrackingCode is the shipment tracking code, if any.

#### `type SaleOffer` (struct)

```go
type SaleOffer struct {
	// Name is the offer name, if any.
	Name string `json:"name,omitempty"`
}
```

SaleOffer identifies the offer used in a [Sale].

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the offer name, if any.

#### `type SaleOrderBump` (struct)

```go
type SaleOrderBump struct {
	// Has reports whether this sale involves an order bump.
	Has bool `json:"has"`
	// IsMainSale reports whether this sale is the main checkout sale.
	IsMainSale bool `json:"isMainSale"`
	// MainSaleID is the main sale identifier when this sale is a bump item.
	MainSaleID int64 `json:"mainSaleId,omitempty"`
}
```

SaleOrderBump describes order bump metadata on a [Sale].

**Campos:**

- `Has` (`bool`) — tag ``json:"has"``: Has reports whether this sale involves an order bump.
- `IsMainSale` (`bool`) — tag ``json:"isMainSale"``: IsMainSale reports whether this sale is the main checkout sale.
- `MainSaleID` (`int64`) — tag ``json:"mainSaleId,omitempty"``: MainSaleID is the main sale identifier when this sale is a bump item.

#### `type SalePartyRef` (struct)

```go
type SalePartyRef struct {
	// ID is the party identifier.
	ID string `json:"id"`
	// Name is the party display name.
	Name string `json:"name"`
}
```

SalePartyRef identifies an affiliate or producer on a [Sale].

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the party identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the party display name.

#### `type SalePayment` (struct)

```go
type SalePayment struct {
	// Method is the high-level payment method (for example, "pix" or "creditCard").
	Method string `json:"method"`
	// Detail is the detailed payment method (for example, "visaCreditCard").
	Detail string `json:"detail"`
	// Link is the payment checkout or bankslip URL, if available.
	Link string `json:"link,omitempty"`
}
```

SalePayment describes payment method details of a [Sale].

**Campos:**

- `Method` (`string`) — tag ``json:"method"``: Method is the high-level payment method (for example, "pix" or "creditCard").
- `Detail` (`string`) — tag ``json:"detail"``: Detail is the detailed payment method (for example, "visaCreditCard").
- `Link` (`string`) — tag ``json:"link,omitempty"``: Link is the payment checkout or bankslip URL, if available.

#### `type SalePerson` (struct)

```go
type SalePerson struct {
	// ID is the person identifier.
	ID string `json:"id"`
	// Name is the person's full name.
	Name string `json:"name"`
	// Email is the person's email address.
	Email string `json:"email"`
	// Document is the person's tax document (CPF/CNPJ).
	Document string `json:"document"`
	// Phone is the primary phone number.
	Phone string `json:"phone"`
	// Phone2 is an optional secondary phone number.
	Phone2 string `json:"phone2,omitempty"`
	// Phone3 is an optional tertiary phone number.
	Phone3 string `json:"phone3,omitempty"`
	// Address is the buyer address returned on detailed sale views.
	Address *SaleAddress `json:"address,omitzero"`
}
```

SalePerson describes a recipient or buyer on a [Sale].

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the person identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the person's full name.
- `Email` (`string`) — tag ``json:"email"``: Email is the person's email address.
- `Document` (`string`) — tag ``json:"document"``: Document is the person's tax document (CPF/CNPJ).
- `Phone` (`string`) — tag ``json:"phone"``: Phone is the primary phone number.
- `Phone2` (`string`) — tag ``json:"phone2,omitempty"``: Phone2 is an optional secondary phone number.
- `Phone3` (`string`) — tag ``json:"phone3,omitempty"``: Phone3 is an optional tertiary phone number.
- `Address` (`*SaleAddress`) — tag ``json:"address,omitzero"``: Address is the buyer address returned on detailed sale views.

#### `type SaleProduct` (struct)

```go
type SaleProduct struct {
	// ID is the product identifier.
	ID string `json:"id"`
	// Name is the product name.
	Name string `json:"name"`
	// Type is the product category (digital, physical, service, ticket, etc.).
	Type string `json:"type"`
	// BillingType is the billing model (recurrence, single, free, other, unknown).
	BillingType string `json:"billingType,omitempty"`
	// SKU is the optional product SKU.
	SKU string `json:"sku,omitempty"`
}
```

SaleProduct describes the product associated with a [Sale] or [ChargebackItem].

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the product identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the product name.
- `Type` (`string`) — tag ``json:"type"``: Type is the product category (digital, physical, service, ticket, etc.).
- `BillingType` (`string`) — tag ``json:"billingType,omitempty"``: BillingType is the billing model (recurrence, single, free, other, unknown).
- `SKU` (`string`) — tag ``json:"sku,omitempty"``: SKU is the optional product SKU.

#### `type SaleRefund` (struct)

```go
type SaleRefund struct {
	// Type is the refund kind ("common" or "partial").
	Type string `json:"type"`
	// Value is the total refunded amount.
	Value Money `json:"value"`
	// PartialValue is the partial refund amount, if applicable.
	PartialValue Money `json:"partialValue"`
	// RefundedAt is the timestamp when the refund completed.
	RefundedAt string `json:"refundedAt,omitempty"`
	// RequestedAt is the timestamp when the refund was requested.
	RequestedAt string `json:"requestedAt,omitempty"`
	// Motive is the refund reason, if provided.
	Motive string `json:"motive,omitempty"`
	// RequesterName is the name of the person who requested the refund.
	RequesterName string `json:"requesterName,omitempty"`
}
```

SaleRefund describes refund details on a [Sale].

**Campos:**

- `Type` (`string`) — tag ``json:"type"``: Type is the refund kind ("common" or "partial").
- `Value` (`Money`) — tag ``json:"value"``: Value is the total refunded amount.
- `PartialValue` (`Money`) — tag ``json:"partialValue"``: PartialValue is the partial refund amount, if applicable.
- `RefundedAt` (`string`) — tag ``json:"refundedAt,omitempty"``: RefundedAt is the timestamp when the refund completed.
- `RequestedAt` (`string`) — tag ``json:"requestedAt,omitempty"``: RequestedAt is the timestamp when the refund was requested.
- `Motive` (`string`) — tag ``json:"motive,omitempty"``: Motive is the refund reason, if provided.
- `RequesterName` (`string`) — tag ``json:"requesterName,omitempty"``: RequesterName is the name of the person who requested the refund.

#### `type SaleStatus` (named)

```go
type SaleStatus string
```

SaleStatus identifies the lifecycle status of a MyEduzz sale.

#### `type SaleUTM` (struct)

```go
type SaleUTM struct {
	// Source is the utm_source parameter.
	Source string `json:"source,omitempty"`
	// Campaign is the utm_campaign parameter.
	Campaign string `json:"campaign,omitempty"`
	// Medium is the utm_medium parameter.
	Medium string `json:"medium,omitempty"`
	// Content is the utm_content parameter.
	Content string `json:"content,omitempty"`
	// Term is the utm_term parameter.
	Term string `json:"term,omitempty"`
}
```

SaleUTM holds UTM marketing attribution parameters captured on a [Sale].

**Campos:**

- `Source` (`string`) — tag ``json:"source,omitempty"``: Source is the utm_source parameter.
- `Campaign` (`string`) — tag ``json:"campaign,omitempty"``: Campaign is the utm_campaign parameter.
- `Medium` (`string`) — tag ``json:"medium,omitempty"``: Medium is the utm_medium parameter.
- `Content` (`string`) — tag ``json:"content,omitempty"``: Content is the utm_content parameter.
- `Term` (`string`) — tag ``json:"term,omitempty"``: Term is the utm_term parameter.

#### `type SalesSummary` (struct)

```go
type SalesSummary struct {
	// Discount is the total discount amount.
	Discount Money `json:"discount"`
	// GrossGain is the total gross gain.
	GrossGain Money `json:"grossGain"`
	// NetGain is the total net gain.
	NetGain Money `json:"netGain"`
	// PartnersGain is the total partners gain.
	PartnersGain Money `json:"partnersGain"`
	// AffiliatesGain is the total affiliates gain.
	AffiliatesGain Money `json:"affiliatesGain"`
	// Fee is the total platform fee.
	Fee Money `json:"fee"`
	// InstallmentSettlementFee is the total installment settlement fee.
	InstallmentSettlementFee Money `json:"installmentSettlementFee"`
	// Others holds other miscellaneous monetary totals.
	Others Money `json:"others"`
	// Total is the gross total amount across matching sales.
	Total Money `json:"total"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

SalesSummary represents aggregated monetary totals returned by
GET /myeduzz/v1/sales/summary.

**Campos:**

- `Discount` (`Money`) — tag ``json:"discount"``: Discount is the total discount amount.
- `GrossGain` (`Money`) — tag ``json:"grossGain"``: GrossGain is the total gross gain.
- `NetGain` (`Money`) — tag ``json:"netGain"``: NetGain is the total net gain.
- `PartnersGain` (`Money`) — tag ``json:"partnersGain"``: PartnersGain is the total partners gain.
- `AffiliatesGain` (`Money`) — tag ``json:"affiliatesGain"``: AffiliatesGain is the total affiliates gain.
- `Fee` (`Money`) — tag ``json:"fee"``: Fee is the total platform fee.
- `InstallmentSettlementFee` (`Money`) — tag ``json:"installmentSettlementFee"``: InstallmentSettlementFee is the total installment settlement fee.
- `Others` (`Money`) — tag ``json:"others"``: Others holds other miscellaneous monetary totals.
- `Total` (`Money`) — tag ``json:"total"``: Total is the gross total amount across matching sales.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API.

**Métodos:**

```go
func (v SalesSummary) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [SalesSummary] merged with any unknown fields preserved in Extra.

```go
func (v *SalesSummary) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [SalesSummary] and preserves unknown JSON keys in Extra.

#### `type SalesSummaryOptions` (struct)

```go
type SalesSummaryOptions struct {
	// StartDate is the required inclusive start timestamp (formatted in UTC Z).
	StartDate time.Time
	// EndDate is the required inclusive end timestamp (formatted in UTC Z).
	EndDate time.Time
	// ContractID filters by subscription contract ID.
	ContractID int64
	// ProductID filters by product ID.
	ProductID int64
	// AffiliateID filters by affiliate ID.
	AffiliateID int64
	// Status filters by sale status.
	Status SaleStatus
}
```

SalesSummaryOptions filters GET /myeduzz/v1/sales/summary.

**Campos:**

- `StartDate` (`time.Time`): StartDate is the required inclusive start timestamp (formatted in UTC Z).
- `EndDate` (`time.Time`): EndDate is the required inclusive end timestamp (formatted in UTC Z).
- `ContractID` (`int64`): ContractID filters by subscription contract ID.
- `ProductID` (`int64`): ProductID filters by product ID.
- `AffiliateID` (`int64`): AffiliateID filters by affiliate ID.
- `Status` (`SaleStatus`): Status filters by sale status.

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

UnmarshalJSON decodes a JSON string or null into s. Following the Go
encoding/json convention, JSON null is a no-op that leaves s untouched. An
empty JSON string "" decodes to the zero secret; any non-string token
returns an error without exposing the raw input.

#### `type SendWebhookSampleInput` (struct)

```go
type SendWebhookSampleInput struct {
	// SubscriptionID is the target webhook subscription identifier.
	SubscriptionID string `json:"subscriptionId"`
	// Event is the event name to simulate.
	Event WebhookEventType `json:"event"`
}
```

SendWebhookSampleInput is the request payload for
POST /webhook/v1/subscription/sample.

**Campos:**

- `SubscriptionID` (`string`) — tag ``json:"subscriptionId"``: SubscriptionID is the target webhook subscription identifier.
- `Event` (`WebhookEventType`) — tag ``json:"event"``: Event is the event name to simulate.

#### `type SetAlpaclassPendingDocumentsInput` (struct)

```go
type SetAlpaclassPendingDocumentsInput struct {
	// PendingDocuments sets whether the student has pending documents.
	PendingDocuments bool `json:"pendingDocuments"`
}
```

SetAlpaclassPendingDocumentsInput is the request payload for
PUT /alpaclass/v1/producer/teams/{teamId}/students/{studentId}/pending-documents.

**Campos:**

- `PendingDocuments` (`bool`) — tag ``json:"pendingDocuments"``: PendingDocuments sets whether the student has pending documents.

#### `type SetSafeVideoDomainsInput` (struct)

```go
type SetSafeVideoDomainsInput struct {
	// Domains lists the allowed embed domain URIs.
	Domains []string `json:"domains"`
}
```

SetSafeVideoDomainsInput is the request payload for
PUT /safevideo/v1/medias/{id}/domains.

**Campos:**

- `Domains` (`[]string`) — tag ``json:"domains"``: Domains lists the allowed embed domain URIs.

#### `type StatusMessage` (struct)

```go
type StatusMessage struct {
	// Code is an optional numeric status code returned by some Nutror endpoints.
	Code int `json:"code,omitempty"`
	// Message is the human-readable status message returned by the API.
	Message string `json:"message"`
}
```

StatusMessage represents a simple message response returned by action
endpoints such as reactivate, bulk-cancel, and recurring-date updates.

**Campos:**

- `Code` (`int`) — tag ``json:"code,omitempty"``: Code is an optional numeric status code returned by some Nutror endpoints.
- `Message` (`string`) — tag ``json:"message"``: Message is the human-readable status message returned by the API.

#### `type Subscription` (struct)

```go
type Subscription struct {
	// ID is the subscription contract identifier.
	ID string `json:"id"`
	// CreatedAt is when the subscription was created.
	CreatedAt string `json:"createdAt"`
	// UpdatedAt is when the subscription was last updated.
	UpdatedAt string `json:"updatedAt"`
	// Status is the current subscription status.
	Status SubscriptionStatus `json:"status"`
	// FirstInvoiceID is the identifier of the first invoice.
	FirstInvoiceID string `json:"firstInvoiceId"`
	// IsFinite reports whether the subscription has a fixed number of cycles.
	IsFinite bool `json:"isFinite"`
	// IsUnlimitedInstallments reports whether installments are unlimited.
	IsUnlimitedInstallments bool `json:"isUnlimitedInstallments"`
	// HasNegotiation reports whether the subscription has an active negotiation.
	HasNegotiation bool `json:"hasNegotiation"`
	// Interruption holds cancellation/suspension details when interrupted.
	Interruption *SubscriptionInterruption `json:"interruption,omitzero"`
	// Recurrence holds billing schedule and cadence.
	Recurrence SubscriptionRecurrence `json:"recurrence"`
	// Charges holds charge counters.
	Charges SubscriptionCharges `json:"charges"`
	// Products lists the products covered by the subscription.
	Products []SubscriptionProduct `json:"products"`
	// Payment holds recurring payment method and price.
	Payment SubscriptionPayment `json:"payment"`
	// Client describes the subscriber.
	Client SubscriptionClient `json:"client"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Subscription is the central MyEduzz subscription type returned by
ListSubscriptions, GetSubscription, and GetSubscriptionCustomer.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the subscription contract identifier.
- `CreatedAt` (`string`) — tag ``json:"createdAt"``: CreatedAt is when the subscription was created.
- `UpdatedAt` (`string`) — tag ``json:"updatedAt"``: UpdatedAt is when the subscription was last updated.
- `Status` (`SubscriptionStatus`) — tag ``json:"status"``: Status is the current subscription status.
- `FirstInvoiceID` (`string`) — tag ``json:"firstInvoiceId"``: FirstInvoiceID is the identifier of the first invoice.
- `IsFinite` (`bool`) — tag ``json:"isFinite"``: IsFinite reports whether the subscription has a fixed number of cycles.
- `IsUnlimitedInstallments` (`bool`) — tag ``json:"isUnlimitedInstallments"``: IsUnlimitedInstallments reports whether installments are unlimited.
- `HasNegotiation` (`bool`) — tag ``json:"hasNegotiation"``: HasNegotiation reports whether the subscription has an active negotiation.
- `Interruption` (`*SubscriptionInterruption`) — tag ``json:"interruption,omitzero"``: Interruption holds cancellation/suspension details when interrupted.
- `Recurrence` (`SubscriptionRecurrence`) — tag ``json:"recurrence"``: Recurrence holds billing schedule and cadence.
- `Charges` (`SubscriptionCharges`) — tag ``json:"charges"``: Charges holds charge counters.
- `Products` (`[]SubscriptionProduct`) — tag ``json:"products"``: Products lists the products covered by the subscription.
- `Payment` (`SubscriptionPayment`) — tag ``json:"payment"``: Payment holds recurring payment method and price.
- `Client` (`SubscriptionClient`) — tag ``json:"client"``: Client describes the subscriber.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API.

**Métodos:**

```go
func (v Subscription) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [Subscription] merged with any unknown fields preserved in Extra.

```go
func (v *Subscription) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [Subscription] and preserves unknown JSON keys in Extra.

#### `type SubscriptionCharges` (struct)

```go
type SubscriptionCharges struct {
	// Total is the total number of charges.
	Total int `json:"total"`
	// Current is the current cycle number.
	Current int `json:"current"`
	// Paid is the count of paid charges.
	Paid int `json:"paid"`
	// Pending is the count of pending charges.
	Pending int `json:"pending"`
	// Negotiated is the count of negotiated charges.
	Negotiated int `json:"negotiated"`
}
```

SubscriptionCharges summarizes charge counts for a subscription.

**Campos:**

- `Total` (`int`) — tag ``json:"total"``: Total is the total number of charges.
- `Current` (`int`) — tag ``json:"current"``: Current is the current cycle number.
- `Paid` (`int`) — tag ``json:"paid"``: Paid is the count of paid charges.
- `Pending` (`int`) — tag ``json:"pending"``: Pending is the count of pending charges.
- `Negotiated` (`int`) — tag ``json:"negotiated"``: Negotiated is the count of negotiated charges.

#### `type SubscriptionClient` (struct)

```go
type SubscriptionClient struct {
	// Name is the subscriber name.
	Name string `json:"name"`
	// Email is the subscriber email.
	Email string `json:"email"`
	// Phone is the subscriber structured phone number.
	Phone MyEduzzPhone `json:"phone"`
}
```

SubscriptionClient describes the subscriber on a [Subscription].

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the subscriber name.
- `Email` (`string`) — tag ``json:"email"``: Email is the subscriber email.
- `Phone` (`MyEduzzPhone`) — tag ``json:"phone"``: Phone is the subscriber structured phone number.

#### `type SubscriptionCustomer` (struct)

```go
type SubscriptionCustomer struct {
	// Name is the subscriber name.
	Name string `json:"name"`
	// Email is the subscriber email address.
	Email string `json:"email"`
	// Phone is the subscriber structured phone number.
	Phone MyEduzzPhone `json:"phone"`
	// Subscriptions lists the subscriber's subscription contracts.
	Subscriptions []Subscription `json:"subscriptions"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

SubscriptionCustomer represents a subscriber and their subscriptions returned
by GET /myeduzz/v1/subscriptions/customers/{email}.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the subscriber name.
- `Email` (`string`) — tag ``json:"email"``: Email is the subscriber email address.
- `Phone` (`MyEduzzPhone`) — tag ``json:"phone"``: Phone is the subscriber structured phone number.
- `Subscriptions` (`[]Subscription`) — tag ``json:"subscriptions"``: Subscriptions lists the subscriber's subscription contracts.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API.

**Métodos:**

```go
func (v SubscriptionCustomer) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [SubscriptionCustomer] merged with any unknown fields preserved in Extra.

```go
func (v *SubscriptionCustomer) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [SubscriptionCustomer] and preserves unknown JSON keys in Extra.

#### `type SubscriptionFrequency` (struct)

```go
type SubscriptionFrequency struct {
	// Type is the cadence unit ("daily", "weekly", "monthly", "yearly").
	Type string `json:"type"`
	// Value is the number of units between charges.
	Value int `json:"value"`
}
```

SubscriptionFrequency describes the billing cadence of a subscription.

**Campos:**

- `Type` (`string`) — tag ``json:"type"``: Type is the cadence unit ("daily", "weekly", "monthly", "yearly").
- `Value` (`int`) — tag ``json:"value"``: Value is the number of units between charges.

#### `type SubscriptionInterruption` (struct)

```go
type SubscriptionInterruption struct {
	// CreatedAt is when the interruption was recorded.
	CreatedAt string `json:"createdAt"`
	// Type is the interruption kind ("cancel" or "suspend").
	Type string `json:"type"`
	// RemoveAccessDate is when student/customer access is scheduled to end.
	RemoveAccessDate string `json:"removeAccessDate"`
	// Reason is the interruption reason.
	Reason string `json:"reason"`
	// Origin identifies where the interruption originated.
	Origin string `json:"origin"`
	// PreviousStatus is the subscription status before the interruption.
	PreviousStatus SubscriptionStatus `json:"previousStatus"`
	// Responsible identifies who triggered the interruption.
	Responsible string `json:"responsible"`
}
```

SubscriptionInterruption holds cancellation or suspension metadata.

**Campos:**

- `CreatedAt` (`string`) — tag ``json:"createdAt"``: CreatedAt is when the interruption was recorded.
- `Type` (`string`) — tag ``json:"type"``: Type is the interruption kind ("cancel" or "suspend").
- `RemoveAccessDate` (`string`) — tag ``json:"removeAccessDate"``: RemoveAccessDate is when student/customer access is scheduled to end.
- `Reason` (`string`) — tag ``json:"reason"``: Reason is the interruption reason.
- `Origin` (`string`) — tag ``json:"origin"``: Origin identifies where the interruption originated.
- `PreviousStatus` (`SubscriptionStatus`) — tag ``json:"previousStatus"``: PreviousStatus is the subscription status before the interruption.
- `Responsible` (`string`) — tag ``json:"responsible"``: Responsible identifies who triggered the interruption.

#### `type SubscriptionInvoice` (struct)

```go
type SubscriptionInvoice struct {
	// ID is the invoice identifier.
	ID string `json:"id"`
	// SubscriptionID is the parent subscription identifier.
	SubscriptionID string `json:"subscriptionId"`
	// CreatedAt is when the invoice was created.
	CreatedAt string `json:"createdAt"`
	// DueDate is the invoice due timestamp.
	DueDate string `json:"dueDate"`
	// Coupon is the coupon code applied, if any.
	Coupon string `json:"coupon"`
	// HasAffiliate reports whether an affiliate is linked to this invoice.
	HasAffiliate bool `json:"hasAffiliate"`
	// Status is the current invoice status.
	Status string `json:"status"`
	// Payment holds payment details.
	Payment SubscriptionInvoicePayment `json:"payment"`
	// Items lists the billed items.
	Items []SubscriptionInvoiceItem `json:"items"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

SubscriptionInvoice represents an invoice belonging to a subscription.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the invoice identifier.
- `SubscriptionID` (`string`) — tag ``json:"subscriptionId"``: SubscriptionID is the parent subscription identifier.
- `CreatedAt` (`string`) — tag ``json:"createdAt"``: CreatedAt is when the invoice was created.
- `DueDate` (`string`) — tag ``json:"dueDate"``: DueDate is the invoice due timestamp.
- `Coupon` (`string`) — tag ``json:"coupon"``: Coupon is the coupon code applied, if any.
- `HasAffiliate` (`bool`) — tag ``json:"hasAffiliate"``: HasAffiliate reports whether an affiliate is linked to this invoice.
- `Status` (`string`) — tag ``json:"status"``: Status is the current invoice status.
- `Payment` (`SubscriptionInvoicePayment`) — tag ``json:"payment"``: Payment holds payment details.
- `Items` (`[]SubscriptionInvoiceItem`) — tag ``json:"items"``: Items lists the billed items.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API.

**Métodos:**

```go
func (v SubscriptionInvoice) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [SubscriptionInvoice] merged with any unknown fields preserved in Extra.

```go
func (v *SubscriptionInvoice) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [SubscriptionInvoice] and preserves unknown JSON keys in Extra.

#### `type SubscriptionInvoiceItem` (struct)

```go
type SubscriptionInvoiceItem struct {
	// Product identifies the billed product.
	Product SubscriptionInvoiceProduct `json:"product"`
	// Description describes the line item.
	Description string `json:"description"`
	// Amount holds unit and total prices.
	Amount SubscriptionInvoiceItemAmount `json:"amount"`
	// Quantity is the billed quantity.
	Quantity int `json:"quantity"`
}
```

SubscriptionInvoiceItem describes one item on a [SubscriptionInvoice].

**Campos:**

- `Product` (`SubscriptionInvoiceProduct`) — tag ``json:"product"``: Product identifies the billed product.
- `Description` (`string`) — tag ``json:"description"``: Description describes the line item.
- `Amount` (`SubscriptionInvoiceItemAmount`) — tag ``json:"amount"``: Amount holds unit and total prices.
- `Quantity` (`int`) — tag ``json:"quantity"``: Quantity is the billed quantity.

#### `type SubscriptionInvoiceItemAmount` (struct)

```go
type SubscriptionInvoiceItemAmount struct {
	// Amount is the unit amount.
	Amount Money `json:"amount"`
	// Total is the line total amount.
	Total Money `json:"total"`
}
```

SubscriptionInvoiceItemAmount holds unit and total monetary amounts for an
invoice line item.

**Campos:**

- `Amount` (`Money`) — tag ``json:"amount"``: Amount is the unit amount.
- `Total` (`Money`) — tag ``json:"total"``: Total is the line total amount.

#### `type SubscriptionInvoicePayment` (struct)

```go
type SubscriptionInvoicePayment struct {
	// Amount is the invoice total amount.
	Amount Money `json:"amount"`
	// Link is the payment URL.
	Link string `json:"link"`
	// Method is the payment method.
	Method string `json:"method"`
}
```

SubscriptionInvoicePayment describes payment info on a [SubscriptionInvoice].

**Campos:**

- `Amount` (`Money`) — tag ``json:"amount"``: Amount is the invoice total amount.
- `Link` (`string`) — tag ``json:"link"``: Link is the payment URL.
- `Method` (`string`) — tag ``json:"method"``: Method is the payment method.

#### `type SubscriptionInvoiceProduct` (struct)

```go
type SubscriptionInvoiceProduct struct {
	// ID is the product identifier.
	ID string `json:"id"`
	// Title is the product title.
	Title string `json:"title"`
}
```

SubscriptionInvoiceProduct identifies a product on a [SubscriptionInvoiceItem].

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the product identifier.
- `Title` (`string`) — tag ``json:"title"``: Title is the product title.

#### `type SubscriptionPayment` (struct)

```go
type SubscriptionPayment struct {
	// Price is the recurring charge amount.
	Price Money `json:"price"`
	// Method is the payment method ("bankslip", "creditcard", "pix", "unknown").
	Method string `json:"method"`
	// Installments is the number of installments.
	Installments int `json:"installments"`
}
```

SubscriptionPayment describes recurring payment terms on a [Subscription].

**Campos:**

- `Price` (`Money`) — tag ``json:"price"``: Price is the recurring charge amount.
- `Method` (`string`) — tag ``json:"method"``: Method is the payment method ("bankslip", "creditcard", "pix", "unknown").
- `Installments` (`int`) — tag ``json:"installments"``: Installments is the number of installments.

#### `type SubscriptionProduct` (struct)

```go
type SubscriptionProduct struct {
	// ID is the product identifier.
	ID string `json:"id"`
	// Title is the product title.
	Title string `json:"title"`
	// HasMembershipFee reports whether the product includes a membership fee.
	HasMembershipFee bool `json:"hasMembershipFee"`
	// MembershipFee is the membership fee amount.
	MembershipFee Money `json:"membershipFee"`
	// Deliveries lists delivery identifiers linked to this product.
	Deliveries []string `json:"deliveries,omitempty"`
}
```

SubscriptionProduct describes a product included in a [Subscription].

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the product identifier.
- `Title` (`string`) — tag ``json:"title"``: Title is the product title.
- `HasMembershipFee` (`bool`) — tag ``json:"hasMembershipFee"``: HasMembershipFee reports whether the product includes a membership fee.
- `MembershipFee` (`Money`) — tag ``json:"membershipFee"``: MembershipFee is the membership fee amount.
- `Deliveries` (`[]string`) — tag ``json:"deliveries,omitempty"``: Deliveries lists delivery identifiers linked to this product.

#### `type SubscriptionRecurrence` (struct)

```go
type SubscriptionRecurrence struct {
	// StartsAt is when the subscription started.
	StartsAt string `json:"startsAt"`
	// NextDueDate is the next scheduled billing date.
	NextDueDate string `json:"nextDueDate"`
	// CurrentDueDate is the current billing cycle due date.
	CurrentDueDate string `json:"currentDueDate"`
	// FinalDueDate is the final due date for finite subscriptions.
	FinalDueDate string `json:"finalDueDate"`
	// FinishesAt is when the subscription ends.
	FinishesAt string `json:"finishesAt"`
	// Frequency describes the billing interval.
	Frequency SubscriptionFrequency `json:"frequency"`
}
```

SubscriptionRecurrence describes schedule dates and billing frequency.

**Campos:**

- `StartsAt` (`string`) — tag ``json:"startsAt"``: StartsAt is when the subscription started.
- `NextDueDate` (`string`) — tag ``json:"nextDueDate"``: NextDueDate is the next scheduled billing date.
- `CurrentDueDate` (`string`) — tag ``json:"currentDueDate"``: CurrentDueDate is the current billing cycle due date.
- `FinalDueDate` (`string`) — tag ``json:"finalDueDate"``: FinalDueDate is the final due date for finite subscriptions.
- `FinishesAt` (`string`) — tag ``json:"finishesAt"``: FinishesAt is when the subscription ends.
- `Frequency` (`SubscriptionFrequency`) — tag ``json:"frequency"``: Frequency describes the billing interval.

#### `type SubscriptionStatus` (named)

```go
type SubscriptionStatus string
```

SubscriptionStatus identifies the status of a MyEduzz subscription contract.

#### `type SunCart` (struct)

```go
type SunCart struct {
	// ID is the created cart identifier.
	ID string `json:"id"`
	// Key is the public cart key.
	Key string `json:"key"`
	// OrderID is the caller-supplied order identifier.
	OrderID string `json:"orderId"`
	// PaymentURL is the checkout URL to redirect the buyer to.
	PaymentURL string `json:"paymentUrl"`
	// PostbackURL is the registered postback URL.
	PostbackURL string `json:"postbackUrl"`
	// ReturnURL is the registered return URL.
	ReturnURL string `json:"returnUrl"`
	// Installments is the configured installment count.
	Installments int `json:"installments"`
	// Items lists the cart items.
	Items []SunCartItem `json:"items"`
	// Customer holds the buyer details.
	Customer SunCartCustomer `json:"customer"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

SunCart represents the created Checkout Sun cart returned by POST /sun/v1/cart.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the created cart identifier.
- `Key` (`string`) — tag ``json:"key"``: Key is the public cart key.
- `OrderID` (`string`) — tag ``json:"orderId"``: OrderID is the caller-supplied order identifier.
- `PaymentURL` (`string`) — tag ``json:"paymentUrl"``: PaymentURL is the checkout URL to redirect the buyer to.
- `PostbackURL` (`string`) — tag ``json:"postbackUrl"``: PostbackURL is the registered postback URL.
- `ReturnURL` (`string`) — tag ``json:"returnUrl"``: ReturnURL is the registered return URL.
- `Installments` (`int`) — tag ``json:"installments"``: Installments is the configured installment count.
- `Items` (`[]SunCartItem`) — tag ``json:"items"``: Items lists the cart items.
- `Customer` (`SunCartCustomer`) — tag ``json:"customer"``: Customer holds the buyer details.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API.

**Métodos:**

```go
func (v SunCart) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [SunCart] merged with any unknown fields preserved in Extra.

```go
func (v *SunCart) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [SunCart] and preserves unknown JSON keys in Extra.

#### `type SunCartAddress` (struct)

```go
type SunCartAddress struct {
	// Street is the street name.
	Street string `json:"street"`
	// Number is the street number.
	Number string `json:"number"`
	// Neighborhood is the neighborhood or district.
	Neighborhood string `json:"neighborhood"`
	// Complement is the address complement.
	Complement string `json:"complement"`
	// PostalCode is the postal code (CEP).
	PostalCode string `json:"postalCode"`
	// State is the state code.
	State string `json:"state"`
}
```

SunCartAddress represents the customer address on a Checkout Sun cart.

**Campos:**

- `Street` (`string`) — tag ``json:"street"``: Street is the street name.
- `Number` (`string`) — tag ``json:"number"``: Number is the street number.
- `Neighborhood` (`string`) — tag ``json:"neighborhood"``: Neighborhood is the neighborhood or district.
- `Complement` (`string`) — tag ``json:"complement"``: Complement is the address complement.
- `PostalCode` (`string`) — tag ``json:"postalCode"``: PostalCode is the postal code (CEP).
- `State` (`string`) — tag ``json:"state"``: State is the state code.

#### `type SunCartCustomer` (struct)

```go
type SunCartCustomer struct {
	// Email is the buyer email address.
	Email string `json:"email"`
	// Name is the buyer full name.
	Name string `json:"name"`
	// Cellphone is the buyer mobile phone.
	Cellphone string `json:"cellphone"`
	// Document is the buyer tax document (CPF/CNPJ).
	Document string `json:"document"`
	// Address is the buyer address.
	Address SunCartAddress `json:"address"`
}
```

SunCartCustomer represents the buyer pre-filled in a Checkout Sun cart.

**Campos:**

- `Email` (`string`) — tag ``json:"email"``: Email is the buyer email address.
- `Name` (`string`) — tag ``json:"name"``: Name is the buyer full name.
- `Cellphone` (`string`) — tag ``json:"cellphone"``: Cellphone is the buyer mobile phone.
- `Document` (`string`) — tag ``json:"document"``: Document is the buyer tax document (CPF/CNPJ).
- `Address` (`SunCartAddress`) — tag ``json:"address"``: Address is the buyer address.

#### `type SunCartItem` (struct)

```go
type SunCartItem struct {
	// ProductID is the Eduzz product identifier.
	ProductID string `json:"productId"`
	// Description is the item description shown at checkout.
	Description string `json:"description"`
	// Price is the exact item price in BRL.
	Price Money `json:"price"`
	// Quantity is the item quantity.
	Quantity int `json:"quantity"`
}
```

SunCartItem represents a single product item inside a Checkout Sun cart.

**Campos:**

- `ProductID` (`string`) — tag ``json:"productId"``: ProductID is the Eduzz product identifier.
- `Description` (`string`) — tag ``json:"description"``: Description is the item description shown at checkout.
- `Price` (`Money`) — tag ``json:"price"``: Price is the exact item price in BRL.
- `Quantity` (`int`) — tag ``json:"quantity"``: Quantity is the item quantity.

#### `type SunService` (struct)

```go
type SunService struct {
	// client is the owning Eduzz API client.
	client *Client
}
```

SunService provides access to Checkout Sun endpoints under /sun/v1.

**Métodos:**

```go
func (s *SunService) CreateCart(ctx context.Context, in CreateSunCartInput) (SunCart, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateSunCartInput`
- **Retornos:** `SunCart`, `*Response`, `error`

CreateCart creates a consolidated Checkout Sun shopping cart
(POST /sun/v1/cart).

This operation creates a checkout billing session and is never retried
automatically.

#### `type Token` (struct)

```go
type Token struct {
	// AccessToken is the bearer token value wrapped in [Secret].
	AccessToken Secret `json:"accessToken,omitzero"`
	// Expiry is the instant after which the token should no longer be used. A
	// zero value indicates the token has no known expiration.
	Expiry time.Time `json:"expiry,omitzero"`
}
```

Token represents an OAuth 2.0 access token and its expiration timestamp.

Because [Secret.MarshalJSON] always emits "[REDACTED]", do not serialize
[Token] directly with encoding/json when implementing [TokenStore]. Persist
Token.AccessToken.Reveal() in an encrypted, access-restricted store and
reconstruct [Token.AccessToken] with [NewSecret] on load.

**Campos:**

- `AccessToken` (`Secret`) — tag ``json:"accessToken,omitzero"``: AccessToken is the bearer token value wrapped in [Secret].
- `Expiry` (`time.Time`) — tag ``json:"expiry,omitzero"``: Expiry is the instant after which the token should no longer be used. A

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
caches OAuth 2.0 tokens from the Eduzz token endpoint using the
client_credentials grant (JSON body). Only one refresh runs at a time;
concurrent callers wait while respecting their own contexts, and canceling
one caller does not abort the refresh for others.

Because Eduzz allows only one active token per application, generating a new
token invalidates all previous tokens. Provide [ClientCredentialsConfig.Store]
when running multiple processes or replicas.

#### `type TokenStore` (interface)

```go
type TokenStore interface {
	// Load returns the currently persisted token. It returns (Token{}, false, nil)
	// when no token is stored.
	Load(ctx context.Context) (Token, bool, error)
	// Save persists token so other processes can reuse it without minting a new
	// token.
	Save(ctx context.Context, token Token) error
}
```

TokenStore persists and loads OAuth 2.0 tokens across processes or servers.
Eduzz allows only one active token per application: generating a new token
immediately invalidates every previous token. Deployments with multiple
workers or servers should share a [TokenStore] (for example backed by Redis
or a database) so only one token is active at a time.

Implementations must persist token.AccessToken.Reveal() (never
json.Marshal(token), which writes "[REDACTED]") in encrypted storage with
restricted access, and reconstruct the secret via [NewSecret] in Load.

**Métodos da interface:**

- `Load` (`func(ctx context.Context) (Token, bool, error)`): Load returns the currently persisted token. It returns (Token{}, false, nil)
- `Save` (`func(ctx context.Context, token Token) error`): Save persists token so other processes can reuse it without minting a new

#### `type Transfer` (struct)

```go
type Transfer struct {
	// ID is the transfer identifier.
	ID string `json:"id"`
	// Value is the exact transferred amount.
	Value Money `json:"value"`
	// RequestedAt is when the transfer was requested.
	RequestedAt string `json:"requestedAt,omitempty"`
	// CompletedAt is when the transfer completed.
	CompletedAt string `json:"completedAt,omitempty"`
	// CreatedAt is when the transfer record was created.
	CreatedAt string `json:"createdAt"`
	// Status is the current transfer status.
	Status string `json:"status"`
	// Details holds optional status details or bank message.
	Details string `json:"details,omitempty"`
	// BankAccount describes the destination bank account.
	BankAccount TransferBankAccount `json:"bankAccount"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Transfer represents a bank transfer returned by
GET /myeduzz/v1/financial/transfers.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the transfer identifier.
- `Value` (`Money`) — tag ``json:"value"``: Value is the exact transferred amount.
- `RequestedAt` (`string`) — tag ``json:"requestedAt,omitempty"``: RequestedAt is when the transfer was requested.
- `CompletedAt` (`string`) — tag ``json:"completedAt,omitempty"``: CompletedAt is when the transfer completed.
- `CreatedAt` (`string`) — tag ``json:"createdAt"``: CreatedAt is when the transfer record was created.
- `Status` (`string`) — tag ``json:"status"``: Status is the current transfer status.
- `Details` (`string`) — tag ``json:"details,omitempty"``: Details holds optional status details or bank message.
- `BankAccount` (`TransferBankAccount`) — tag ``json:"bankAccount"``: BankAccount describes the destination bank account.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API.

**Métodos:**

```go
func (v Transfer) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [Transfer] merged with any unknown fields preserved in Extra.

```go
func (v *Transfer) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [Transfer] and preserves unknown JSON keys in Extra.

#### `type TransferBankAccount` (struct)

```go
type TransferBankAccount struct {
	// Type is the account kind ("checkingAccount" or "savingsAccount").
	Type string `json:"type,omitempty"`
	// BankCode is the bank institution code.
	BankCode string `json:"bankCode"`
	// Agency is the bank branch number.
	Agency string `json:"agency"`
	// Account is the bank account number.
	Account string `json:"account"`
}
```

TransferBankAccount describes the destination bank account of a [Transfer].

**Campos:**

- `Type` (`string`) — tag ``json:"type,omitempty"``: Type is the account kind ("checkingAccount" or "savingsAccount").
- `BankCode` (`string`) — tag ``json:"bankCode"``: BankCode is the bank institution code.
- `Agency` (`string`) — tag ``json:"agency"``: Agency is the bank branch number.
- `Account` (`string`) — tag ``json:"account"``: Account is the bank account number.

#### `type UpdateBlinketAttendanceInput` (struct)

```go
type UpdateBlinketAttendanceInput struct {
	// Name is the new ticket holder name.
	Name string `json:"name"`
	// Document is the new ticket holder document.
	Document string `json:"document"`
	// DocumentType is "cpf" or "passport".
	DocumentType string `json:"documentType"`
	// Email is the new ticket holder email.
	Email string `json:"email"`
	// Phone is the optional new ticket holder phone.
	Phone string `json:"phone,omitempty"`
}
```

UpdateBlinketAttendanceInput is the request payload for
PUT /blinket/v1/attendance-list/update-by-invitekey/{id}.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the new ticket holder name.
- `Document` (`string`) — tag ``json:"document"``: Document is the new ticket holder document.
- `DocumentType` (`string`) — tag ``json:"documentType"``: DocumentType is "cpf" or "passport".
- `Email` (`string`) — tag ``json:"email"``: Email is the new ticket holder email.
- `Phone` (`string`) — tag ``json:"phone,omitempty"``: Phone is the optional new ticket holder phone.

#### `type UpdateHeyCampMemberInput` (struct)

```go
type UpdateHeyCampMemberInput struct {
	// Email is the updated email address.
	Email string `json:"email"`
	// SocialMedias holds updated social media links.
	SocialMedias HeyCampSocialMedias `json:"socialMedias"`
}
```

UpdateHeyCampMemberInput is the request payload for PUT /heycamp/v1/members/{memberId}.

**Campos:**

- `Email` (`string`) — tag ``json:"email"``: Email is the updated email address.
- `SocialMedias` (`HeyCampSocialMedias`) — tag ``json:"socialMedias"``: SocialMedias holds updated social media links.

#### `type UpdateNutrorCourseAdvancedInput` (struct)

```go
type UpdateNutrorCourseAdvancedInput struct {
	// DaysAvailable is the access duration in days.
	DaysAvailable int `json:"daysAvailable"`
	// ReleaseDate is the course release date.
	ReleaseDate string `json:"releaseDate"`
	// ProgressBar enables or disables the progress bar.
	ProgressBar bool `json:"progressBar"`
	// PixelFacebook is the Meta pixel identifier.
	PixelFacebook string `json:"pixelFacebook"`
	// PixelGoogleAnalytics is the Google Analytics identifier.
	PixelGoogleAnalytics string `json:"pixelGoogleAnalytics"`
	// Duration is the course duration.
	Duration int `json:"duration"`
	// CertificateProgress is the minimum progress percentage for certification.
	CertificateProgress int `json:"certificateProgress"`
	// CertificateEnabled enables or disables certificates.
	CertificateEnabled bool `json:"certificateEnabled"`
	// SupportExternalURL is the external support link.
	SupportExternalURL string `json:"supportExternalUrl"`
	// AllowMultipleAccess allows or disallows concurrent logins.
	AllowMultipleAccess bool `json:"allowMultipleAccess"`
	// SecretaryStatus enables or disables the student secretary feature.
	SecretaryStatus bool `json:"secretaryStatus"`
	// SecretaryURL is the secretary URL.
	SecretaryURL string `json:"secretaryUrl"`
}
```

UpdateNutrorCourseAdvancedInput is the request payload for
PUT /nutror/v1/courses/{courseId}/advanced.

**Campos:**

- `DaysAvailable` (`int`) — tag ``json:"daysAvailable"``: DaysAvailable is the access duration in days.
- `ReleaseDate` (`string`) — tag ``json:"releaseDate"``: ReleaseDate is the course release date.
- `ProgressBar` (`bool`) — tag ``json:"progressBar"``: ProgressBar enables or disables the progress bar.
- `PixelFacebook` (`string`) — tag ``json:"pixelFacebook"``: PixelFacebook is the Meta pixel identifier.
- `PixelGoogleAnalytics` (`string`) — tag ``json:"pixelGoogleAnalytics"``: PixelGoogleAnalytics is the Google Analytics identifier.
- `Duration` (`int`) — tag ``json:"duration"``: Duration is the course duration.
- `CertificateProgress` (`int`) — tag ``json:"certificateProgress"``: CertificateProgress is the minimum progress percentage for certification.
- `CertificateEnabled` (`bool`) — tag ``json:"certificateEnabled"``: CertificateEnabled enables or disables certificates.
- `SupportExternalURL` (`string`) — tag ``json:"supportExternalUrl"``: SupportExternalURL is the external support link.
- `AllowMultipleAccess` (`bool`) — tag ``json:"allowMultipleAccess"``: AllowMultipleAccess allows or disallows concurrent logins.
- `SecretaryStatus` (`bool`) — tag ``json:"secretaryStatus"``: SecretaryStatus enables or disables the student secretary feature.
- `SecretaryURL` (`string`) — tag ``json:"secretaryUrl"``: SecretaryURL is the secretary URL.

#### `type UpdateNutrorCourseCustomizationInput` (struct)

```go
type UpdateNutrorCourseCustomizationInput struct {
	// LessonsDefaultImage is the default lesson cover image URL.
	LessonsDefaultImage string `json:"lessonsDefaultImage"`
	// ModulesDefaultImage is the default module cover image URL.
	ModulesDefaultImage string `json:"modulesDefaultImage"`
	// Background is the course background image URL or color.
	Background string `json:"background"`
}
```

UpdateNutrorCourseCustomizationInput is the request payload for
PUT /nutror/v1/courses/{courseId}/customization.

**Campos:**

- `LessonsDefaultImage` (`string`) — tag ``json:"lessonsDefaultImage"``: LessonsDefaultImage is the default lesson cover image URL.
- `ModulesDefaultImage` (`string`) — tag ``json:"modulesDefaultImage"``: ModulesDefaultImage is the default module cover image URL.
- `Background` (`string`) — tag ``json:"background"``: Background is the course background image URL or color.

#### `type UpdateNutrorCourseInput` (struct)

```go
type UpdateNutrorCourseInput struct {
	// Title is the course title.
	Title string `json:"title"`
	// Description is the course description.
	Description string `json:"description"`
	// AuthorID is the author identifier.
	AuthorID int64 `json:"authorId"`
	// Published sets whether the course is published.
	Published bool `json:"published"`
}
```

UpdateNutrorCourseInput is the request payload for PUT /nutror/v1/courses/{courseId}.

**Campos:**

- `Title` (`string`) — tag ``json:"title"``: Title is the course title.
- `Description` (`string`) — tag ``json:"description"``: Description is the course description.
- `AuthorID` (`int64`) — tag ``json:"authorId"``: AuthorID is the author identifier.
- `Published` (`bool`) — tag ``json:"published"``: Published sets whether the course is published.

#### `type UpdateNutrorModuleInput` (struct)

```go
type UpdateNutrorModuleInput struct {
	// Title is the module title.
	Title string `json:"title"`
	// DaysLocked is the number of days the module stays locked.
	DaysLocked int `json:"daysLocked"`
	// IsDraft sets whether the module is a draft.
	IsDraft bool `json:"isDraft"`
	// AvailableDays is the number of days the module remains available.
	AvailableDays int `json:"availableDays"`
	// ReleaseDate is the release date.
	ReleaseDate string `json:"releaseDate"`
	// Sequence is the display ordering index.
	Sequence int `json:"sequence"`
	// IsFree sets whether the module is free to preview.
	IsFree bool `json:"isFree"`
}
```

UpdateNutrorModuleInput is the request payload for
PUT /nutror/v1/courses/{courseId}/modules/{moduleId}.

**Campos:**

- `Title` (`string`) — tag ``json:"title"``: Title is the module title.
- `DaysLocked` (`int`) — tag ``json:"daysLocked"``: DaysLocked is the number of days the module stays locked.
- `IsDraft` (`bool`) — tag ``json:"isDraft"``: IsDraft sets whether the module is a draft.
- `AvailableDays` (`int`) — tag ``json:"availableDays"``: AvailableDays is the number of days the module remains available.
- `ReleaseDate` (`string`) — tag ``json:"releaseDate"``: ReleaseDate is the release date.
- `Sequence` (`int`) — tag ``json:"sequence"``: Sequence is the display ordering index.
- `IsFree` (`bool`) — tag ``json:"isFree"``: IsFree sets whether the module is free to preview.

#### `type UpdateSafeVideoMediaInput` (struct)

```go
type UpdateSafeVideoMediaInput struct {
	// Title is the new media title.
	Title string `json:"title"`
	// Description is the new media description.
	Description string `json:"description"`
}
```

UpdateSafeVideoMediaInput is the request payload for
PUT /safevideo/v1/medias/{id}.

**Campos:**

- `Title` (`string`) — tag ``json:"title"``: Title is the new media title.
- `Description` (`string`) — tag ``json:"description"``: Description is the new media description.

#### `type UpdateWebhookStatusInput` (struct)

```go
type UpdateWebhookStatusInput struct {
	// Status is the target subscription status (for example, "active" or "inactive").
	Status string `json:"status"`
}
```

UpdateWebhookStatusInput is the request payload for
POST /webhook/v1/subscription/{id}/status.

**Campos:**

- `Status` (`string`) — tag ``json:"status"``: Status is the target subscription status (for example, "active" or "inactive").

#### `type WebhookEvent` (struct)

```go
type WebhookEvent struct {
	// ID is the unique event delivery identifier suitable for deduplication.
	ID string `json:"id"`
	// Event is the Eduzz event name (for example, "myeduzz.invoice_paid" or "ping").
	Event WebhookEventType `json:"event"`
	// Data holds the raw JSON event payload.
	Data json.RawMessage `json:"data"`
	// SentDate is the UTC timestamp when Eduzz sent the event.
	SentDate string `json:"sentDate"`
	// Extra preserves unknown JSON fields returned in the webhook envelope.
	Extra map[string]json.RawMessage `json:"-"`
}
```

WebhookEvent represents a verified webhook delivery from Eduzz. Use [ID] to
deduplicate redeliveries.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the unique event delivery identifier suitable for deduplication.
- `Event` (`WebhookEventType`) — tag ``json:"event"``: Event is the Eduzz event name (for example, "myeduzz.invoice_paid" or "ping").
- `Data` (`json.RawMessage`) — tag ``json:"data"``: Data holds the raw JSON event payload.
- `SentDate` (`string`) — tag ``json:"sentDate"``: SentDate is the UTC timestamp when Eduzz sent the event.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned in the webhook envelope.

**Construtores:**

```go
func ParseWebhook(payload []byte, header http.Header, secret Secret, opts ...WebhookOption) (WebhookEvent, error)
```

- **Parâmetros:** `payload []byte`, `header http.Header`, `secret Secret`, `opts ...WebhookOption`
- **Retornos:** `WebhookEvent`, `error`

ParseWebhook verifies the webhook signature using [VerifyWebhook] and decodes
payload into a [WebhookEvent].

```go
func ParseWebhookRequest(r *http.Request, secret Secret, opts ...WebhookOption) (WebhookEvent, error)
```

- **Parâmetros:** `r *http.Request`, `secret Secret`, `opts ...WebhookOption`
- **Retornos:** `WebhookEvent`, `error`

ParseWebhookRequest reads the bounded body of r, verifies its x-signature
header using [VerifyWebhook], and decodes the [WebhookEvent].

**Métodos:**

```go
func (e WebhookEvent) DecodeMyEduzz() (WebhookMyEduzzData, error)
```

- **Retornos:** `WebhookMyEduzzData`, `error`

DecodeMyEduzz decodes [WebhookEvent.Data] as a [WebhookMyEduzzData].

```go
func (e WebhookEvent) DecodePing() (WebhookPingData, error)
```

- **Retornos:** `WebhookPingData`, `error`

DecodePing decodes [WebhookEvent.Data] as a [WebhookPingData].

```go
func (v WebhookEvent) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [WebhookEvent] merged with any unknown fields preserved in Extra.

```go
func (v *WebhookEvent) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [WebhookEvent] and preserves unknown JSON keys in Extra.

#### `type WebhookEventRef` (struct)

```go
type WebhookEventRef struct {
	// Name is the Eduzz webhook event name (for example, "myeduzz.invoice_paid").
	Name WebhookEventType `json:"name"`
}
```

WebhookEventRef identifies an event name in webhook subscription requests
and create/update responses.

**Campos:**

- `Name` (`WebhookEventType`) — tag ``json:"name"``: Name is the Eduzz webhook event name (for example, "myeduzz.invoice_paid").

#### `type WebhookEventType` (named)

```go
type WebhookEventType string
```

WebhookEventType identifies an Eduzz webhook event name. Unknown event names
are preserved as string values so future Eduzz events decode without error.

**Construtores:**

```go
func KnownWebhookEvents() []WebhookEventType
```

- **Retornos:** `[]WebhookEventType`

KnownWebhookEvents returns a slice containing all 70 documented Eduzz webhook
event types (ping plus 69 domain events).

#### `type WebhookFilter` (struct)

```go
type WebhookFilter struct {
	// Metadata is the metadata field name to filter on.
	Metadata string `json:"metadata"`
	// Values lists the matching metadata values.
	Values []string `json:"values"`
}
```

WebhookFilter defines a metadata filter on a webhook subscription.

**Campos:**

- `Metadata` (`string`) — tag ``json:"metadata"``: Metadata is the metadata field name to filter on.
- `Values` (`[]string`) — tag ``json:"values"``: Values lists the matching metadata values.

#### `type WebhookIDResult` (struct)

```go
type WebhookIDResult struct {
	// ID is the updated subscription identifier.
	ID string `json:"id"`
}
```

WebhookIDResult is the response returned by
POST /webhook/v1/subscription/{id}/status.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the updated subscription identifier.

#### `type WebhookMyEduzzData` (struct)

```go
type WebhookMyEduzzData struct {
	// ID is the invoice, contract, or commission identifier.
	ID string `json:"id,omitempty"`
	// Status is the current resource status.
	Status string `json:"status,omitempty"`
	// Producer holds the producer info including legacy OriginSecret (wrapped in Secret).
	Producer *WebhookMyEduzzProducer `json:"producer,omitzero"`
	// Extra preserves unknown JSON fields returned in MyEduzz webhook data.
	Extra map[string]json.RawMessage `json:"-"`
}
```

WebhookMyEduzzData models the common fields of MyEduzz webhook event data.

**Campos:**

- `ID` (`string`) — tag ``json:"id,omitempty"``: ID is the invoice, contract, or commission identifier.
- `Status` (`string`) — tag ``json:"status,omitempty"``: Status is the current resource status.
- `Producer` (`*WebhookMyEduzzProducer`) — tag ``json:"producer,omitzero"``: Producer holds the producer info including legacy OriginSecret (wrapped in Secret).
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned in MyEduzz webhook data.

**Métodos:**

```go
func (v WebhookMyEduzzData) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [WebhookMyEduzzData] merged with any unknown fields preserved in Extra.

```go
func (v *WebhookMyEduzzData) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [WebhookMyEduzzData] and preserves unknown JSON keys in Extra.

#### `type WebhookMyEduzzProducer` (struct)

```go
type WebhookMyEduzzProducer struct {
	// ID is the producer Eduzz identifier.
	ID string `json:"id,omitempty"`
	// Name is the producer name.
	Name string `json:"name,omitempty"`
	// Email is the producer email.
	Email string `json:"email,omitempty"`
	// OriginSecret is a legacy compatibility token inside MyEduzz payloads.
	// It is NOT proof of webhook authenticity; use x-signature verification.
	OriginSecret Secret `json:"originSecret,omitzero"`
	// Extra preserves unknown JSON fields returned in the webhook producer object.
	Extra map[string]json.RawMessage `json:"-"`
}
```

WebhookMyEduzzProducer models the producer object in MyEduzz webhook
payloads. OriginSecret is wrapped in [Secret] so it never leaks in logs or
JSON output; it must not be used as proof of webhook authenticity (always
verify the x-signature header with [VerifyWebhook]).

**Campos:**

- `ID` (`string`) — tag ``json:"id,omitempty"``: ID is the producer Eduzz identifier.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the producer name.
- `Email` (`string`) — tag ``json:"email,omitempty"``: Email is the producer email.
- `OriginSecret` (`Secret`) — tag ``json:"originSecret,omitzero"``: OriginSecret is a legacy compatibility token inside MyEduzz payloads.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned in the webhook producer object.

**Métodos:**

```go
func (v WebhookMyEduzzProducer) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [WebhookMyEduzzProducer] merged with any unknown fields preserved in Extra.

```go
func (v *WebhookMyEduzzProducer) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [WebhookMyEduzzProducer] and preserves unknown JSON keys in Extra.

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

WithWebhookHeader overrides the HTTP header name inspected for the webhook
signature (default [DefaultWebhookHeader], "x-signature").

```go
func WithWebhookMaxBytes(n int64) WebhookOption
```

- **Parâmetros:** `n int64`
- **Retornos:** `WebhookOption`

WithWebhookMaxBytes overrides the maximum webhook payload size in bytes
(default [DefaultMaxWebhookBytes], 1 MiB). Non-positive values are ignored.

#### `type WebhookOrigin` (struct)

```go
type WebhookOrigin struct {
	// ID is the origin identifier.
	ID string `json:"id"`
	// Name is the human-readable origin name (for example, "Nutror").
	Name string `json:"name"`
	// Prefix is the event name prefix (for example, "nutror").
	Prefix string `json:"prefix"`
	// Events lists the events available for this origin.
	Events []WebhookOriginEvent `json:"events"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

WebhookOrigin describes a webhook event origin returned by
GET /webhook/v1/origin.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the origin identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the human-readable origin name (for example, "Nutror").
- `Prefix` (`string`) — tag ``json:"prefix"``: Prefix is the event name prefix (for example, "nutror").
- `Events` (`[]WebhookOriginEvent`) — tag ``json:"events"``: Events lists the events available for this origin.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API.

**Métodos:**

```go
func (v WebhookOrigin) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [WebhookOrigin] merged with any unknown fields preserved in Extra.

```go
func (v *WebhookOrigin) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [WebhookOrigin] and preserves unknown JSON keys in Extra.

#### `type WebhookOriginEvent` (struct)

```go
type WebhookOriginEvent struct {
	// Name is the event identifier (for example, "nutror.lesson_watched").
	Name WebhookEventType `json:"name"`
	// Metadata lists available filter metadata keys for this event.
	Metadata []string `json:"metadata"`
	// Description describes when this event fires.
	Description string `json:"description"`
}
```

WebhookOriginEvent describes an event exposed by a [WebhookOrigin].

**Campos:**

- `Name` (`WebhookEventType`) — tag ``json:"name"``: Name is the event identifier (for example, "nutror.lesson_watched").
- `Metadata` (`[]string`) — tag ``json:"metadata"``: Metadata lists available filter metadata keys for this event.
- `Description` (`string`) — tag ``json:"description"``: Description describes when this event fires.

#### `type WebhookPingData` (struct)

```go
type WebhookPingData struct {
	// Message is typically "ping".
	Message string `json:"message"`
}
```

WebhookPingData models the payload of a "ping" verification webhook.

**Campos:**

- `Message` (`string`) — tag ``json:"message"``: Message is typically "ping".

#### `type WebhookSampleResult` (struct)

```go
type WebhookSampleResult struct {
	// StatusCode is the HTTP status returned by the destination webhook URL.
	StatusCode int `json:"statusCode"`
	// Body is the response body returned by the destination webhook URL.
	Body string `json:"body"`
	// TimeTaken is the round-trip delivery duration in milliseconds.
	TimeTaken int64 `json:"timeTaken"`
}
```

WebhookSampleResult is the delivery result returned by
POST /webhook/v1/subscription/sample.

**Campos:**

- `StatusCode` (`int`) — tag ``json:"statusCode"``: StatusCode is the HTTP status returned by the destination webhook URL.
- `Body` (`string`) — tag ``json:"body"``: Body is the response body returned by the destination webhook URL.
- `TimeTaken` (`int64`) — tag ``json:"timeTaken"``: TimeTaken is the round-trip delivery duration in milliseconds.

#### `type WebhookSecret` (struct)

```go
type WebhookSecret struct {
	// ID is the secret record identifier.
	ID string `json:"id"`
	// Name is the secret display name.
	Name string `json:"name"`
	// AppID is the owning Eduzz application identifier.
	AppID string `json:"appId"`
	// Secret is the HMAC-SHA256 signing secret wrapped in [Secret].
	Secret Secret `json:"secret,omitzero"`
	// Default reports whether this is the default signing secret for the app.
	Default bool `json:"default"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

WebhookSecret represents the signing secret returned by
GET /webhook/v1/secret. The Secret field is wrapped in [Secret] so it is
never exposed in logs, fmt output, or marshaled JSON.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the secret record identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the secret display name.
- `AppID` (`string`) — tag ``json:"appId"``: AppID is the owning Eduzz application identifier.
- `Secret` (`Secret`) — tag ``json:"secret,omitzero"``: Secret is the HMAC-SHA256 signing secret wrapped in [Secret].
- `Default` (`bool`) — tag ``json:"default"``: Default reports whether this is the default signing secret for the app.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API.

**Métodos:**

```go
func (v WebhookSecret) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [WebhookSecret] merged with any unknown fields preserved in Extra.

```go
func (v *WebhookSecret) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [WebhookSecret] and preserves unknown JSON keys in Extra.

#### `type WebhookSubscription` (struct)

```go
type WebhookSubscription struct {
	// ID is the subscription identifier.
	ID string `json:"id"`
	// Name is the webhook configuration name.
	Name string `json:"name"`
	// SecretID is the public identifier of the signing secret used by this subscription.
	SecretID string `json:"secretId"`
	// Events lists the subscribed event objects.
	Events []WebhookEventRef `json:"events"`
	// URL is the destination webhook URL.
	URL string `json:"url"`
	// Status is the current subscription status ("active", "inactive", etc.).
	Status string `json:"status"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

WebhookSubscription represents a webhook subscription returned by
POST /webhook/v1/subscription and PUT /webhook/v1/subscription/{subscriptionId}.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the subscription identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the webhook configuration name.
- `SecretID` (`string`) — tag ``json:"secretId"``: SecretID is the public identifier of the signing secret used by this subscription.
- `Events` (`[]WebhookEventRef`) — tag ``json:"events"``: Events lists the subscribed event objects.
- `URL` (`string`) — tag ``json:"url"``: URL is the destination webhook URL.
- `Status` (`string`) — tag ``json:"status"``: Status is the current subscription status ("active", "inactive", etc.).
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API.

**Métodos:**

```go
func (v WebhookSubscription) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [WebhookSubscription] merged with any unknown fields preserved in Extra.

```go
func (v *WebhookSubscription) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [WebhookSubscription] and preserves unknown JSON keys in Extra.

#### `type WebhookSubscriptionInput` (struct)

```go
type WebhookSubscriptionInput struct {
	// Name is the human-readable name of the webhook configuration.
	Name string `json:"name"`
	// URL is the destination HTTPS endpoint that receives webhook POSTs.
	URL string `json:"url"`
	// Events lists the subscribed events.
	Events []WebhookEventRef `json:"events"`
	// Filters holds optional event metadata filters.
	Filters []WebhookFilter `json:"filters,omitempty"`
}
```

WebhookSubscriptionInput is the request payload for creating or updating a
webhook subscription.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the human-readable name of the webhook configuration.
- `URL` (`string`) — tag ``json:"url"``: URL is the destination HTTPS endpoint that receives webhook POSTs.
- `Events` (`[]WebhookEventRef`) — tag ``json:"events"``: Events lists the subscribed events.
- `Filters` (`[]WebhookFilter`) — tag ``json:"filters,omitempty"``: Filters holds optional event metadata filters.

#### `type WebhookSubscriptionSummary` (struct)

```go
type WebhookSubscriptionSummary struct {
	// ID is the subscription identifier.
	ID string `json:"id"`
	// SecretID is the public identifier of the signing secret used by this subscription.
	SecretID string `json:"secretId"`
	// Name is the webhook configuration name.
	Name string `json:"name"`
	// Status is the current subscription status.
	Status string `json:"status"`
	// URL is the destination webhook URL.
	URL string `json:"url"`
	// Events lists the subscribed event names.
	Events []WebhookEventType `json:"events"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

WebhookSubscriptionSummary represents a webhook subscription returned by
GET /webhook/v1/subscription.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the subscription identifier.
- `SecretID` (`string`) — tag ``json:"secretId"``: SecretID is the public identifier of the signing secret used by this subscription.
- `Name` (`string`) — tag ``json:"name"``: Name is the webhook configuration name.
- `Status` (`string`) — tag ``json:"status"``: Status is the current subscription status.
- `URL` (`string`) — tag ``json:"url"``: URL is the destination webhook URL.
- `Events` (`[]WebhookEventType`) — tag ``json:"events"``: Events lists the subscribed event names.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API.

**Métodos:**

```go
func (v WebhookSubscriptionSummary) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [WebhookSubscriptionSummary] merged with any unknown fields preserved in Extra.

```go
func (v *WebhookSubscriptionSummary) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [WebhookSubscriptionSummary] and preserves unknown JSON keys in Extra.

#### `type WebhooksService` (struct)

```go
type WebhooksService struct {
	// client is the owning Eduzz API client.
	client *Client
}
```

WebhooksService provides access to Eduzz webhook management endpoints under
/webhook/v1.

**Métodos:**

```go
func (s *WebhooksService) CreateSubscription(ctx context.Context, in WebhookSubscriptionInput) (WebhookSubscription, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in WebhookSubscriptionInput`
- **Retornos:** `WebhookSubscription`, `*Response`, `error`

CreateSubscription creates a new webhook subscription
(POST /webhook/v1/subscription).

This operation creates a remote webhook registration and is never retried
automatically.

```go
func (s *WebhooksService) DeleteSubscriptionByID(ctx context.Context, id string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `*Response`, `error`

DeleteSubscriptionByID removes a webhook subscription by ID
(DELETE /webhook/v1/subscription/{id}).

This operation permanently deletes data and is never retried automatically.

```go
func (s *WebhooksService) DeleteSubscriptionByURL(ctx context.Context) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `*Response`, `error`

DeleteSubscriptionByURL removes a webhook subscription by URL
(DELETE /webhook/v1/subscription).

This operation permanently deletes data and is never retried automatically.

```go
func (s *WebhooksService) GetOriginSample(ctx context.Context, event WebhookEventType) (WebhookEvent, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `event WebhookEventType`
- **Retornos:** `WebhookEvent`, `*Response`, `error`

GetOriginSample returns an example webhook event payload for event
(GET /webhook/v1/origin/sample/{event}).

```go
func (s *WebhooksService) GetSecret(ctx context.Context) (WebhookSecret, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `WebhookSecret`, `*Response`, `error`

GetSecret retrieves the application's webhook signing secret used to verify
x-signature headers (GET /webhook/v1/secret).

```go
func (s *WebhooksService) ListOrigins(ctx context.Context) ([]WebhookOrigin, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `[]WebhookOrigin`, `*Response`, `error`

ListOrigins lists available webhook origins and their events
(GET /webhook/v1/origin).

```go
func (s *WebhooksService) ListSubscriptions(ctx context.Context, opts ListWebhookSubscriptionsOptions) ([]WebhookSubscriptionSummary, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListWebhookSubscriptionsOptions`
- **Retornos:** `[]WebhookSubscriptionSummary`, `*Response`, `error`

ListSubscriptions lists webhook subscriptions (GET /webhook/v1/subscription).

```go
func (s *WebhooksService) SendSample(ctx context.Context, in SendWebhookSampleInput) (WebhookSampleResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SendWebhookSampleInput`
- **Retornos:** `WebhookSampleResult`, `*Response`, `error`

SendSample triggers a test webhook delivery to a subscription
(POST /webhook/v1/subscription/sample).

This operation triggers an external HTTP delivery and is never retried
automatically.

```go
func (s *WebhooksService) UpdateSubscription(ctx context.Context, subscriptionID string, in WebhookSubscriptionInput) (WebhookSubscription, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `subscriptionID string`, `in WebhookSubscriptionInput`
- **Retornos:** `WebhookSubscription`, `*Response`, `error`

UpdateSubscription updates an existing webhook subscription
(PUT /webhook/v1/subscription/{subscriptionId}).

This operation mutates remote webhook configuration and is never retried
automatically.

```go
func (s *WebhooksService) UpdateSubscriptionStatus(ctx context.Context, id string, in UpdateWebhookStatusInput) (WebhookIDResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `in UpdateWebhookStatusInput`
- **Retornos:** `WebhookIDResult`, `*Response`, `error`

UpdateSubscriptionStatus enables or disables a webhook subscription
(POST /webhook/v1/subscription/{id}/status).

This operation mutates webhook delivery state and is never retried
automatically.

## Pacote `eduzztest`

```go
import "github.com/promovaweb/go-sdk/connectors/eduzz/eduzztest"
```

Package eduzztest provides an in-memory fake Eduzz API server and webhook
signing helper for testing applications that use github.com/promovaweb/go-sdk/connectors/eduzz
without network calls or real credentials.

### Funções

```go
func SignWebhook(payload []byte, secret eduzz.Secret) http.Header
```

- **Parâmetros:** `payload []byte`, `secret eduzz.Secret`
- **Retornos:** `http.Header`

SignWebhook computes an Eduzz x-signature header (hexadecimal HMAC-SHA256
over the raw payload bytes) using secret. The returned [http.Header] can be
passed directly to [eduzz.VerifyWebhook] or [eduzz.ParseWebhook].

```go
func WriteErrors(w http.ResponseWriter, status int, items ...eduzz.ErrorItem)
```

- **Parâmetros:** `w http.ResponseWriter`, `status int`, `items ...eduzz.ErrorItem`

WriteErrors writes a JSON multi-error response with HTTP status and items
compatible with [*eduzz.APIError.Errors].

```go
func WriteRateLimitHeaders(w http.ResponseWriter, limit, remaining int, reset time.Duration)
```

- **Parâmetros:** `w http.ResponseWriter`, `limit int`, `remaining int`, `reset time.Duration`

WriteRateLimitHeaders writes RateLimit-Limit, RateLimit-Remaining, and
RateLimit-Reset (in whole seconds) headers to w.

### Tipos

#### `type Option` (named)

```go
type Option func(*serverConfig)
```

Option configures a fake [Server] created by [NewServer].

**Construtores:**

```go
func WithAccountUser(user eduzz.AccountUser) Option
```

- **Parâmetros:** `user eduzz.AccountUser`
- **Retornos:** `Option`

WithAccountUser sets the [eduzz.AccountUser] returned by GET /accounts/v1/me.

```go
func WithBasePath(prefix string) Option
```

- **Parâmetros:** `prefix string`
- **Retornos:** `Option`

WithBasePath overrides the optional URL path prefix for built-in API routes.

```go
func WithBearerToken(token eduzz.Secret) Option
```

- **Parâmetros:** `token eduzz.Secret`
- **Retornos:** `Option`

WithBearerToken configures [Server] to require "Authorization: Bearer <token>"
on built-in API routes and configures [Server.Client] with the same token.

```go
func WithProducts(products ...eduzz.Product) Option
```

- **Parâmetros:** `products ...eduzz.Product`
- **Retornos:** `Option`

WithProducts seeds the fake [Server] with initial [eduzz.Product] records.

```go
func WithRateLimit(limit, remaining int, reset time.Duration) Option
```

- **Parâmetros:** `limit int`, `remaining int`, `reset time.Duration`
- **Retornos:** `Option`

WithRateLimit configures [Server] to attach RateLimit-Limit,
RateLimit-Remaining, and RateLimit-Reset headers to every built-in response.

#### `type RecordedRequest` (struct)

```go
type RecordedRequest struct {
	// Method is the HTTP request method.
	Method string
	// Path is the request URL path without query parameters.
	Path string
	// Query is a cloned copy of the request URL query parameters.
	Query url.Values
	// Header is a cloned copy of the request HTTP headers.
	Header http.Header
	// Body is a copied slice of the raw request body bytes.
	Body []byte
}
```

RecordedRequest is an immutable snapshot of an HTTP request received by
[Server].

**Campos:**

- `Method` (`string`): Method is the HTTP request method.
- `Path` (`string`): Path is the request URL path without query parameters.
- `Query` (`url.Values`): Query is a cloned copy of the request URL query parameters.
- `Header` (`http.Header`): Header is a cloned copy of the request HTTP headers.
- `Body` (`[]byte`): Body is a copied slice of the raw request body bytes.

#### `type Server` (struct)

```go
type Server struct {
	// tb is the test helper passed to [NewServer].
	tb testing.TB
	// srv is the underlying local HTTP test server.
	srv *httptest.Server
	// basePath is the configured URL path prefix (default "").
	basePath string
	// token is the optional Bearer token required on built-in API routes.
	token eduzz.Secret
	// accountUser is returned by GET /accounts/v1/me.
	accountUser eduzz.AccountUser
	// rateLimit, when Present, is written as RateLimit-* headers on built-in responses.
	rateLimit eduzz.RateLimit
	// reqSeq generates unique X-Request-Id values for responses.
	reqSeq atomic.Uint64

	// mu guards overrides, requests, and products.
	mu sync.RWMutex
	// overrides stores custom route handlers registered via [Server.Handle].
	overrides *http.ServeMux
	// hasOverrides reports whether any custom route has been registered.
	hasOverrides bool
	// requests stores recorded requests in arrival order.
	requests []RecordedRequest
	// products maps product ID to the stored [eduzz.Product].
	products map[string]eduzz.Product
}
```

Server is an in-memory fake Eduzz API server backed by [httptest.Server].
All methods are safe for concurrent use.

**Construtores:**

```go
func NewServer(t testing.TB, opts ...Option) *Server
```

- **Parâmetros:** `t testing.TB`, `opts ...Option`
- **Retornos:** `*Server`

NewServer starts a local fake Eduzz API [Server] and registers [Server.Close]
with t.Cleanup.

**Métodos:**

```go
func (s *Server) AddProduct(prod eduzz.Product)
```

- **Parâmetros:** `prod eduzz.Product`

AddProduct inserts or replaces prod in the in-memory product store.

```go
func (s *Server) Client(opts ...eduzz.Option) *eduzz.Client
```

- **Parâmetros:** `opts ...eduzz.Option`
- **Retornos:** `*eduzz.Client`

Client constructs an [*eduzz.Client] pointed at this [Server] with retries
disabled by default. Additional opts are applied after the server defaults
and may override them.

```go
func (s *Server) Close()
```

Close shuts down the underlying [httptest.Server]. It is safe to call
multiple times.

```go
func (s *Server) Handle(pattern string, handler http.Handler)
```

- **Parâmetros:** `pattern string`, `handler http.Handler`

Handle registers handler for pattern using [http.ServeMux] pattern syntax.
Registered handlers take precedence over the built-in fake API routes.

```go
func (s *Server) HandleFunc(pattern string, fn http.HandlerFunc)
```

- **Parâmetros:** `pattern string`, `fn http.HandlerFunc`

HandleFunc registers fn for pattern using [http.ServeMux] pattern syntax.
Registered handlers take precedence over the built-in fake API routes.

```go
func (s *Server) Product(id string) (eduzz.Product, bool)
```

- **Parâmetros:** `id string`
- **Retornos:** `eduzz.Product`, `bool`

Product looks up a product by id in the in-memory store.

```go
func (s *Server) Requests() []RecordedRequest
```

- **Retornos:** `[]RecordedRequest`

Requests returns deep copies of all HTTP requests received by [Server] in
arrival order.

```go
func (s *Server) ResetRequests()
```

ResetRequests clears all recorded requests from [Server].

```go
func (s *Server) URL() string
```

- **Retornos:** `string`

URL returns the base URL of the fake server including its configured path
prefix.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/eduzz/examples/basic"
```

Command basic demonstrates calling Accounts.Me and listing MyEduzz products.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/eduzz/examples/oauth2"
```

Command oauth2 demonstrates OAuth 2.0 client_credentials authentication with
the Eduzz API.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/eduzz/examples/webhook"
```

Command webhook demonstrates verifying Eduzz x-signature webhooks.

