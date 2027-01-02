# Referência Completa de API — `github.com/promovaweb/go-sdk/core/tenant`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 4 tipo(s), 10 função(ões), 2 método(s), 2 constante(s), 2 variável(is)

## Pacote `tenant`

```go
import "github.com/promovaweb/go-sdk/core/tenant"
```

Package tenant provides fail-closed multi-tenant validation, context
propagation, and net/http middleware using only the Go standard library.

### Constantes

- `DefaultHeader` = `"X-Tenant-ID"`: DefaultHeader is the default HTTP header checked by HeaderExtractor.
- `MaxIDLength` = `128`: MaxIDLength is the maximum permitted length of a tenant identifier.

### Variáveis e Erros

- `ErrInvalidTenant`: ErrInvalidTenant indicates that a tenant identifier failed validation.
- `ErrMissingTenant`: ErrMissingTenant indicates that no tenant identifier was provided or found in context.

### Funções

```go
func FromContext(ctx context.Context) (string, bool)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `string`, `bool`

FromContext retrieves the tenant ID from ctx.
It returns ("", false) when ctx is nil, contains no tenant, or contains an invalid tenant.

```go
func Middleware(extractor Extractor, opts ...Option) func(http.Handler) http.Handler
```

- **Parâmetros:** `extractor Extractor`, `opts ...Option`
- **Retornos:** `func(http.Handler) http.Handler`

Middleware returns a fail-closed net/http middleware that extracts and
validates the tenant ID from every request and stores it in the request
context. Missing or invalid tenant IDs are rejected with HTTP 400 by default.

```go
func MustWithTenant(ctx context.Context, id string) context.Context
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `context.Context`

MustWithTenant attaches id to ctx or panics if id is empty or invalid.

```go
func Require(ctx context.Context) (string, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `string`, `error`

Require retrieves the tenant ID from ctx or returns ErrMissingTenant when absent.

```go
func Validate(id string) error
```

- **Parâmetros:** `id string`
- **Retornos:** `error`

Validate checks that id is non-empty, at most 128 characters, contains only
safe characters [a-zA-Z0-9._-], and does not contain path traversal segments.

```go
func WithTenant(ctx context.Context, id string) (context.Context, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `context.Context`, `error`

WithTenant validates id and returns a derived context carrying the tenant ID.
It is fail-closed: an invalid or empty id returns a nil context and an error.

### Tipos

#### `type ErrorHandler` (named)

```go
type ErrorHandler func(w http.ResponseWriter, r *http.Request, err error)
```

ErrorHandler handles missing or invalid tenant errors in Middleware.

#### `type Extractor` (named)

```go
type Extractor func(*http.Request) (string, error)
```

Extractor extracts a tenant identifier from an incoming HTTP request.
It should return ErrMissingTenant when the extractor's source is absent.

**Construtores:**

```go
func ChainExtractor(extractors ...Extractor) Extractor
```

- **Parâmetros:** `extractors ...Extractor`
- **Retornos:** `Extractor`

ChainExtractor tries each extractor in order and returns the first extracted
tenant ID. If an extractor returns ErrMissingTenant, the next extractor is
tried. Any other error (such as ErrInvalidTenant) fails closed immediately.

```go
func HeaderExtractor(header string) Extractor
```

- **Parâmetros:** `header string`
- **Retornos:** `Extractor`

HeaderExtractor returns an Extractor that reads the tenant ID from the given
HTTP header. When header is empty, DefaultHeader ("X-Tenant-ID") is used.

```go
func SubdomainExtractor(baseDomain string) Extractor
```

- **Parâmetros:** `baseDomain string`
- **Retornos:** `Extractor`

SubdomainExtractor returns an Extractor that extracts the tenant ID from the
subdomain preceding baseDomain in the request Host header.

#### `type ID` (named)

```go
type ID string
```

ID represents a validated tenant identifier.

**Métodos:**

```go
func (id ID) String() string
```

- **Retornos:** `string`

String returns the string representation of the tenant ID.

```go
func (id ID) Validate() error
```

- **Retornos:** `error`

Validate validates the tenant ID.

#### `type Option` (named)

```go
type Option func(*middlewareConfig)
```

Option configures Middleware behavior.

**Construtores:**

```go
func WithErrorHandler(fn ErrorHandler) Option
```

- **Parâmetros:** `fn ErrorHandler`
- **Retornos:** `Option`

WithErrorHandler customizes the HTTP response written when tenant extraction
or validation fails.

