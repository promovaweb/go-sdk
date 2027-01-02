# Referência Completa de API — `github.com/promovaweb/go-sdk/runtime/api`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 5 tipo(s), 9 função(ões), 13 método(s), 0 constante(s), 5 variável(is)

## Pacote `api`

```go
import "github.com/promovaweb/go-sdk/runtime/api"
```

Package api provides a reusable, standard-library-only HTTP REST client for
Go integrations. It includes secret masking, typed API errors with sentinel
matching, safe retry policies that protect mutations against duplication,
and generic cursor pagination.

### Variáveis e Erros

- `ErrForbidden`: ErrForbidden matches HTTP 403 Forbidden responses.
- `ErrNotFound`: ErrNotFound matches HTTP 404 Not Found responses.
- `ErrRateLimited`: ErrRateLimited matches HTTP 429 Too Many Requests responses.
- `ErrServer`: ErrServer matches HTTP 5xx server error responses.
- `ErrUnauthorized`: ErrUnauthorized matches HTTP 401 Unauthorized responses.

### Tipos

#### `type APIError` (struct)

```go
type APIError struct {
	StatusCode int           `json:"status_code"`
	Code       string        `json:"code,omitempty"`
	Message    string        `json:"message,omitempty"`
	RequestID  string        `json:"request_id,omitempty"`
	RetryAfter time.Duration `json:"retry_after,omitempty"`
	Body       string        `json:"body,omitempty"`
}
```

APIError represents an unsuccessful HTTP response returned by an upstream API.
Use errors.As to inspect fields and errors.Is to match against ErrUnauthorized,
ErrForbidden, ErrNotFound, ErrRateLimited, or ErrServer.

**Campos:**

- `StatusCode` (`int`) — tag ``json:"status_code"``
- `Code` (`string`) — tag ``json:"code,omitempty"``
- `Message` (`string`) — tag ``json:"message,omitempty"``
- `RequestID` (`string`) — tag ``json:"request_id,omitempty"``
- `RetryAfter` (`time.Duration`) — tag ``json:"retry_after,omitempty"``
- `Body` (`string`) — tag ``json:"body,omitempty"``

**Métodos:**

```go
func (e *APIError) Error() string
```

- **Retornos:** `string`

Error implements the error interface.

```go
func (e *APIError) Is(target error) bool
```

- **Parâmetros:** `target error`
- **Retornos:** `bool`

Is reports whether e matches one of the sentinel errors defined by this package.

#### `type Client` (struct)

```go
type Client struct {
	baseURL          *url.URL
	httpClient       *http.Client
	userAgent        string
	bearerToken      Secret
	headers          http.Header
	maxRetries       int
	retryBaseDelay   time.Duration
	timeout          time.Duration
	hasTimeout       bool
	maxResponseBytes int64
	validationErr    error
}
```

Client is a reusable HTTP REST client built exclusively on the Go standard library.
It is safe for concurrent use by multiple goroutines once constructed.

**Construtores:**

```go
func NewClient(baseURL string, opts ...Option) (*Client, error)
```

- **Parâmetros:** `baseURL string`, `opts ...Option`
- **Retornos:** `*Client`, `error`

NewClient creates a new REST API client targeting baseURL.

**Métodos:**

```go
func (c *Client) Delete(ctx context.Context, path string, out any) error
```

- **Parâmetros:** `ctx context.Context`, `path string`, `out any`
- **Retornos:** `error`

Delete sends an HTTP DELETE request to path and optionally decodes the JSON response into out.

```go
func (c *Client) Do(ctx context.Context, method, path string, body, out any) error
```

- **Parâmetros:** `ctx context.Context`, `method string`, `path string`, `body any`, `out any`
- **Retornos:** `error`

Do executes an HTTP request with optional JSON request encoding and optional JSON
response decoding. Automatic retries with exponential backoff and Retry-After
support apply exclusively to GET and HEAD requests.

```go
func (c *Client) Get(ctx context.Context, path string, out any) error
```

- **Parâmetros:** `ctx context.Context`, `path string`, `out any`
- **Retornos:** `error`

Get sends an HTTP GET request to path and optionally decodes the JSON response into out.

```go
func (c *Client) Patch(ctx context.Context, path string, body, out any) error
```

- **Parâmetros:** `ctx context.Context`, `path string`, `body any`, `out any`
- **Retornos:** `error`

Patch sends an HTTP PATCH request with an optional JSON body and decodes the response into out.

```go
func (c *Client) Post(ctx context.Context, path string, body, out any) error
```

- **Parâmetros:** `ctx context.Context`, `path string`, `body any`, `out any`
- **Retornos:** `error`

Post sends an HTTP POST request with an optional JSON body and decodes the response into out.

```go
func (c *Client) Put(ctx context.Context, path string, body, out any) error
```

- **Parâmetros:** `ctx context.Context`, `path string`, `body any`, `out any`
- **Retornos:** `error`

Put sends an HTTP PUT request with an optional JSON body and decodes the response into out.

#### `type Option` (named)

```go
type Option func(*Client)
```

Option configures a Client during construction via NewClient.

**Construtores:**

```go
func WithBearerToken(token Secret) Option
```

- **Parâmetros:** `token Secret`
- **Retornos:** `Option`

WithBearerToken configures a Bearer token sent in the Authorization header.
The token is automatically redacted from returned error messages and bodies.

```go
func WithHTTPClient(hc *http.Client) Option
```

- **Parâmetros:** `hc *http.Client`
- **Retornos:** `Option`

WithHTTPClient sets the underlying *http.Client used to perform requests.
The provided client is shallow-copied so the caller's instance is never mutated.

```go
func WithHeader(key, value string) Option
```

- **Parâmetros:** `key string`, `value string`
- **Retornos:** `Option`

WithHeader adds a default HTTP header sent on every request.

```go
func WithMaxResponseBytes(n int64) Option
```

- **Parâmetros:** `n int64`
- **Retornos:** `Option`

WithMaxResponseBytes sets the maximum number of bytes read from an HTTP response body.

```go
func WithMaxRetries(n int) Option
```

- **Parâmetros:** `n int`
- **Retornos:** `Option`

WithMaxRetries sets the maximum number of automatic retry attempts for
idempotent read methods (GET and HEAD). Write methods never retry.

```go
func WithRetryBaseDelay(d time.Duration) Option
```

- **Parâmetros:** `d time.Duration`
- **Retornos:** `Option`

WithRetryBaseDelay sets the initial delay for exponential backoff between retries.

```go
func WithTimeout(d time.Duration) Option
```

- **Parâmetros:** `d time.Duration`
- **Retornos:** `Option`

WithTimeout sets the timeout on the underlying HTTP client.

```go
func WithUserAgent(userAgent string) Option
```

- **Parâmetros:** `userAgent string`
- **Retornos:** `Option`

WithUserAgent sets the User-Agent header sent on every request.

#### `type Page` (struct)

```go
type Page[T any] struct {
	Items      []T    `json:"items"`
	NextCursor string `json:"next_cursor,omitempty"`
	Total      int    `json:"total,omitempty"`
	HasMore    bool   `json:"has_more"`
}
```

Page represents a generic paginated API response.

**Campos:**

- `Items` (`[]T`) — tag ``json:"items"``
- `NextCursor` (`string`) — tag ``json:"next_cursor,omitempty"``
- `Total` (`int`) — tag ``json:"total,omitempty"``
- `HasMore` (`bool`) — tag ``json:"has_more"``

#### `type Secret` (named)

```go
type Secret string
```

Secret holds a sensitive string value such as an API key or bearer token.
Its String, GoString, MarshalText, and MarshalJSON methods always emit
"[REDACTED]" to prevent accidental leakage in logs, error messages, or
serialized payloads. Call Value to access the underlying plaintext.

**Métodos:**

```go
func (s Secret) GoString() string
```

- **Retornos:** `string`

GoString implements fmt.GoStringer and always returns "[REDACTED]".

```go
func (s Secret) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON implements json.Marshaler and always returns the JSON string "[REDACTED]".

```go
func (s Secret) MarshalText() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalText implements encoding.TextMarshaler and always returns "[REDACTED]".

```go
func (s Secret) String() string
```

- **Retornos:** `string`

String implements fmt.Stringer and always returns "[REDACTED]".

```go
func (s Secret) Value() string
```

- **Retornos:** `string`

Value returns the underlying plaintext secret value.

