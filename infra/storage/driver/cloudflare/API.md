# Referência Completa de API — `github.com/promovaweb/go-sdk/infra/storage/driver/cloudflare`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 4 tipo(s), 3 função(ões), 11 método(s), 0 constante(s), 6 variável(is)

## Pacote `cloudflare`

```go
import "github.com/promovaweb/go-sdk/infra/storage/driver/cloudflare"
```

Package cloudflare implements storage.Store and storage.Signer over the
Cloudflare R2 S3-compatible API using only the Go standard library.

### Variáveis e Erros

- `ErrInvalidTTL`: ErrInvalidTTL is returned when a presigned URL TTL is <= 0 or exceeds 7 days.
- `ErrMissingAccessKeyID`: ErrMissingAccessKeyID is returned when Config.AccessKeyID is empty.
- `ErrMissingAccountID`: ErrMissingAccountID is returned when Config.AccountID is empty and no custom Endpoint is set.
- `ErrMissingBucket`: ErrMissingBucket is returned when Config.Bucket is empty.
- `ErrMissingSecretAccessKey`: ErrMissingSecretAccessKey is returned when Config.SecretAccessKey is empty.
- `ErrUnsupportedMethod`: ErrUnsupportedMethod is returned when SignedURL receives an unsupported HTTP method.

### Tipos

#### `type APIError` (struct)

```go
type APIError struct {
	StatusCode int
	Code       string
	Message    string
}
```

APIError represents an error returned by the Cloudflare R2 S3-compatible API.
Sensitive credentials are always redacted from Code and Message.

**Campos:**

- `StatusCode` (`int`)
- `Code` (`string`)
- `Message` (`string`)

**Métodos:**

```go
func (e *APIError) Error() string
```

- **Retornos:** `string`

Error implements the error interface.

#### `type Config` (struct)

```go
type Config struct {
	AccountID       string
	Bucket          string
	AccessKeyID     string
	SecretAccessKey string
	Endpoint        string
	PublicBaseURL   string
}
```

Config configures a Cloudflare R2 storage driver.

**Campos:**

- `AccountID` (`string`)
- `Bucket` (`string`)
- `AccessKeyID` (`string`)
- `SecretAccessKey` (`string`)
- `Endpoint` (`string`)
- `PublicBaseURL` (`string`)

#### `type Option` (named)

```go
type Option func(*Store)
```

Option customizes a Store instance.

**Construtores:**

```go
func WithClock(clock func() time.Time) Option
```

- **Parâmetros:** `clock func() time.Time`
- **Retornos:** `Option`

WithClock overrides the clock function used for SigV4 signing timestamps.

```go
func WithHTTPClient(client *http.Client) Option
```

- **Parâmetros:** `client *http.Client`
- **Retornos:** `Option`

WithHTTPClient overrides the default HTTP client used by the driver.

#### `type Store` (struct)

```go
type Store struct {
	accountID       string
	bucket          string
	accessKeyID     string
	secretAccessKey string
	endpoint        string
	publicBaseURL   string
	httpClient      *http.Client
	clock           func() time.Time
}
```

Store implements storage.Store and storage.Signer backed by Cloudflare R2.

**Construtores:**

```go
func New(cfg Config, opts ...Option) (*Store, error)
```

- **Parâmetros:** `cfg Config`, `opts ...Option`
- **Retornos:** `*Store`, `error`

New creates a new Cloudflare R2 Store from cfg and optional functional options.

**Métodos:**

```go
func (s *Store) Delete(ctx context.Context, key string) error
```

- **Parâmetros:** `ctx context.Context`, `key string`
- **Retornos:** `error`

Delete removes an object from Cloudflare R2.

```go
func (s *Store) Exists(ctx context.Context, key string) (bool, error)
```

- **Parâmetros:** `ctx context.Context`, `key string`
- **Retornos:** `bool`, `error`

Exists reports whether an object exists in Cloudflare R2 using a HEAD request.

```go
func (s *Store) Get(ctx context.Context, key string) (io.ReadCloser, storage.ObjectInfo, error)
```

- **Parâmetros:** `ctx context.Context`, `key string`
- **Retornos:** `io.ReadCloser`, `storage.ObjectInfo`, `error`

Get downloads an object and its metadata from Cloudflare R2.

```go
func (s *Store) List(ctx context.Context, prefix string) ([]storage.ObjectInfo, error)
```

- **Parâmetros:** `ctx context.Context`, `prefix string`
- **Retornos:** `[]storage.ObjectInfo`, `error`

List returns metadata for all objects matching prefix using S3 ListObjectsV2,
following pagination via continuation-token and sorting results by key.

```go
func (s *Store) PresignGet(ctx context.Context, key string, ttl time.Duration) (string, error)
```

- **Parâmetros:** `ctx context.Context`, `key string`, `ttl time.Duration`
- **Retornos:** `string`, `error`

PresignGet generates a SigV4 query-string presigned URL for downloading key.

```go
func (s *Store) PresignPut(ctx context.Context, key string, ttl time.Duration) (string, error)
```

- **Parâmetros:** `ctx context.Context`, `key string`, `ttl time.Duration`
- **Retornos:** `string`, `error`

PresignPut generates a SigV4 query-string presigned URL for uploading key.

```go
func (s *Store) PublicURL(key string) (string, error)
```

- **Parâmetros:** `key string`
- **Retornos:** `string`, `error`

PublicURL returns the public URL for key when Config.PublicBaseURL is configured.

```go
func (s *Store) Put(ctx context.Context, key string, r io.Reader, opts storage.PutOptions) (storage.ObjectInfo, error)
```

- **Parâmetros:** `ctx context.Context`, `key string`, `r io.Reader`, `opts storage.PutOptions`
- **Retornos:** `storage.ObjectInfo`, `error`

Put uploads an object to Cloudflare R2, computing its SHA-256 payload hash
for SigV4 and enforcing opts.MaxBytes when greater than zero.

```go
func (s *Store) SignedURL(ctx context.Context, key string, method string, ttl time.Duration) (string, error)
```

- **Parâmetros:** `ctx context.Context`, `key string`, `method string`, `ttl time.Duration`
- **Retornos:** `string`, `error`

SignedURL implements storage.Signer by generating a SigV4 query-string
presigned URL for GET, PUT, HEAD, or DELETE requests.

```go
func (s *Store) Stat(ctx context.Context, key string) (storage.ObjectInfo, error)
```

- **Parâmetros:** `ctx context.Context`, `key string`
- **Retornos:** `storage.ObjectInfo`, `error`

Stat retrieves object metadata via an HTTP HEAD request without downloading the payload.

