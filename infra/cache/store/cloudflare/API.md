# Referência Completa de API — `github.com/promovaweb/go-sdk/infra/cache/store/cloudflare`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 4 tipo(s), 4 função(ões), 6 método(s), 2 constante(s), 3 variável(is)

## Pacote `cloudflare`

```go
import "github.com/promovaweb/go-sdk/infra/cache/store/cloudflare"
```

Package cloudflare implements cache.Store backed by the Cloudflare Workers KV REST API
using only the Go standard library and github.com/promovaweb/go-sdk/cache.

### Constantes

- `DefaultBaseURL` = `"https://api.cloudflare.com/client/v4"`: DefaultBaseURL is the default Cloudflare API v4 base URL.
- `MinExpirationTTLSeconds` = `60`: MinExpirationTTLSeconds is the minimum expiration_ttl accepted by Cloudflare Workers KV.

### Variáveis e Erros

- `ErrMissingAPIToken`: ErrMissingAPIToken is returned when Config.APIToken is empty.
- `ErrMissingAccountID`: ErrMissingAccountID is returned when Config.AccountID is empty.
- `ErrMissingNamespaceID`: ErrMissingNamespaceID is returned when Config.NamespaceID is empty.

### Tipos

#### `type APIError` (struct)

```go
type APIError struct {
	StatusCode int
	Method     string
	Endpoint   string
	Message    string
	Codes      []int
}
```

APIError represents an error returned by the Cloudflare Workers KV REST API.
Any occurrence of the configured API token is automatically redacted.

**Campos:**

- `StatusCode` (`int`)
- `Method` (`string`)
- `Endpoint` (`string`)
- `Message` (`string`)
- `Codes` (`[]int`)

**Métodos:**

```go
func (e *APIError) Error() string
```

- **Retornos:** `string`

Error implements the error interface.

#### `type Config` (struct)

```go
type Config struct {
	AccountID   string
	NamespaceID string
	APIToken    string
	BaseURL     string
	KeyPrefix   string
	HTTPClient  *http.Client
}
```

Config holds the connection settings for Cloudflare Workers KV.

**Campos:**

- `AccountID` (`string`)
- `NamespaceID` (`string`)
- `APIToken` (`string`)
- `BaseURL` (`string`)
- `KeyPrefix` (`string`)
- `HTTPClient` (`*http.Client`)

#### `type Option` (named)

```go
type Option func(*Config)
```

Option customizes a Store during construction.

**Construtores:**

```go
func WithBaseURL(baseURL string) Option
```

- **Parâmetros:** `baseURL string`
- **Retornos:** `Option`

WithBaseURL overrides the Cloudflare API base URL.

```go
func WithHTTPClient(client *http.Client) Option
```

- **Parâmetros:** `client *http.Client`
- **Retornos:** `Option`

WithHTTPClient sets a custom *http.Client for API requests.

```go
func WithKeyPrefix(prefix string) Option
```

- **Parâmetros:** `prefix string`
- **Retornos:** `Option`

WithKeyPrefix sets an optional prefix prepended to all keys.

#### `type Store` (struct)

```go
type Store struct {
	accountID   string
	namespaceID string
	apiToken    string
	baseURL     string
	keyPrefix   string
	httpClient  *http.Client
}
```

Store implements cache.Store over the Cloudflare Workers KV REST API.

**Construtores:**

```go
func New(cfg Config, opts ...Option) (*Store, error)
```

- **Parâmetros:** `cfg Config`, `opts ...Option`
- **Retornos:** `*Store`, `error`

New creates a new Cloudflare Workers KV cache store.

**Métodos:**

```go
func (s *Store) Clear(ctx context.Context) error
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `error`

Clear lists all keys (scoped by KeyPrefix when configured) and deletes them in bulk.

```go
func (s *Store) Delete(ctx context.Context, key string) error
```

- **Parâmetros:** `ctx context.Context`, `key string`
- **Retornos:** `error`

Delete removes key from the KV namespace. Deleting a missing key (404) is treated as a no-op.

```go
func (s *Store) Get(ctx context.Context, key string) ([]byte, error)
```

- **Parâmetros:** `ctx context.Context`, `key string`
- **Retornos:** `[]byte`, `error`

Get retrieves the value stored under key.
It returns cache.ErrNotFound when the key does not exist.

```go
func (s *Store) Has(ctx context.Context, key string) (bool, error)
```

- **Parâmetros:** `ctx context.Context`, `key string`
- **Retornos:** `bool`, `error`

Has reports whether key exists in the KV namespace.

```go
func (s *Store) Set(ctx context.Context, key string, value []byte, ttl time.Duration) error
```

- **Parâmetros:** `ctx context.Context`, `key string`, `value []byte`, `ttl time.Duration`
- **Retornos:** `error`

Set stores value under key with an optional TTL.
When ttl > 0, expiration_ttl is sent in seconds (rounded up, minimum 60s per Cloudflare KV limits).

