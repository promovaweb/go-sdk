# Referência Completa de API — `github.com/promovaweb/go-sdk/infra/storage/driver/supabase`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 4 tipo(s), 2 função(ões), 8 método(s), 0 constante(s), 0 variável(is)

## Pacote `supabase`

```go
import "github.com/promovaweb/go-sdk/infra/storage/driver/supabase"
```

Package supabase implements a storage.Store and storage.Signer backed by the
Supabase Storage REST API using only the Go standard library.

### Tipos

#### `type APIError` (struct)

```go
type APIError struct {
	StatusCode int
	Code       string
	Message    string
}
```

APIError represents an error returned by the Supabase Storage REST API.
All fields are automatically redacted to prevent APIKey leakage.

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
	// ProjectURL is the base URL of the Supabase project
	// (e.g. "https://<ref>.supabase.co").
	ProjectURL string
	// APIKey is the Supabase anon or service_role API key sent in both
	// "apikey" and "Authorization: Bearer <APIKey>" headers.
	APIKey string
	// Bucket is the target Supabase Storage bucket name.
	Bucket string
	// Upsert enables overwriting existing objects on Put by sending
	// the "x-upsert: true" header.
	Upsert bool
}
```

Config configures a Supabase Storage Disk.

**Campos:**

- `ProjectURL` (`string`): ProjectURL is the base URL of the Supabase project
- `APIKey` (`string`): APIKey is the Supabase anon or service_role API key sent in both
- `Bucket` (`string`): Bucket is the target Supabase Storage bucket name.
- `Upsert` (`bool`): Upsert enables overwriting existing objects on Put by sending

#### `type Disk` (struct)

```go
type Disk struct {
	cfg        Config
	projectURL string
	httpClient *http.Client
}
```

Disk implements storage.Store, storage.Signer, and Exists over the
Supabase Storage REST API.

**Construtores:**

```go
func New(cfg Config, opts ...Option) (*Disk, error)
```

- **Parâmetros:** `cfg Config`, `opts ...Option`
- **Retornos:** `*Disk`, `error`

New validates cfg and creates a new Supabase Storage Disk.

**Métodos:**

```go
func (d *Disk) Delete(ctx context.Context, key string) error
```

- **Parâmetros:** `ctx context.Context`, `key string`
- **Retornos:** `error`

Delete removes an object from the bucket.

```go
func (d *Disk) Exists(ctx context.Context, key string) (bool, error)
```

- **Parâmetros:** `ctx context.Context`, `key string`
- **Retornos:** `bool`, `error`

Exists reports whether the object exists in the bucket.

```go
func (d *Disk) Get(ctx context.Context, key string) (io.ReadCloser, storage.ObjectInfo, error)
```

- **Parâmetros:** `ctx context.Context`, `key string`
- **Retornos:** `io.ReadCloser`, `storage.ObjectInfo`, `error`

Get downloads an object and returns its body stream and metadata.

```go
func (d *Disk) List(ctx context.Context, prefix string) ([]storage.ObjectInfo, error)
```

- **Parâmetros:** `ctx context.Context`, `prefix string`
- **Retornos:** `[]storage.ObjectInfo`, `error`

List returns metadata for objects under prefix, sorted by key.

```go
func (d *Disk) Put(ctx context.Context, key string, r io.Reader, opts storage.PutOptions) (storage.ObjectInfo, error)
```

- **Parâmetros:** `ctx context.Context`, `key string`, `r io.Reader`, `opts storage.PutOptions`
- **Retornos:** `storage.ObjectInfo`, `error`

Put uploads an object to the configured Supabase Storage bucket.

```go
func (d *Disk) SignedURL(ctx context.Context, key string, method string, ttl time.Duration) (string, error)
```

- **Parâmetros:** `ctx context.Context`, `key string`, `method string`, `ttl time.Duration`
- **Retornos:** `string`, `error`

SignedURL generates a pre-signed URL for downloading an object via
POST /storage/v1/object/sign/<bucket>/<key>.

```go
func (d *Disk) Stat(ctx context.Context, key string) (storage.ObjectInfo, error)
```

- **Parâmetros:** `ctx context.Context`, `key string`
- **Retornos:** `storage.ObjectInfo`, `error`

Stat retrieves object metadata without downloading the payload.

#### `type Option` (named)

```go
type Option func(*Disk)
```

Option customizes a Disk created with New.

**Construtores:**

```go
func WithHTTPClient(client *http.Client) Option
```

- **Parâmetros:** `client *http.Client`
- **Retornos:** `Option`

WithHTTPClient overrides the default *http.Client used for REST requests.

