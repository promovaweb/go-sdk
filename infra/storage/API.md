# Referência Completa de API — `github.com/promovaweb/go-sdk/infra/storage`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 6 tipo(s), 3 função(ões), 12 método(s), 0 constante(s), 4 variável(is)

## Pacote `storage`

```go
import "github.com/promovaweb/go-sdk/infra/storage"
```

Package storage provides a standard-library-only abstraction for object and
file storage with an in-memory implementation and a fail-closed multi-tenant
wrapper.

### Variáveis e Erros

- `ErrInvalidKey`: ErrInvalidKey indicates that an object key or prefix is empty or malformed.
- `ErrNotFound`: ErrNotFound indicates that the requested object does not exist.
- `ErrPathTraversal`: ErrPathTraversal indicates that a key attempts path traversal or uses a leading slash.
- `ErrTooLarge`: ErrTooLarge indicates that the object payload exceeds PutOptions.MaxBytes.

### Funções

```go
func CleanKey(key string) (string, error)
```

- **Parâmetros:** `key string`
- **Retornos:** `string`, `error`

CleanKey validates and normalizes an object key.
It rejects empty keys, null bytes, backslashes, leading slashes, and any
path traversal segments ("..").

### Tipos

#### `type MemoryStore` (struct)

```go
type MemoryStore struct {
	mu      sync.RWMutex
	objects map[string]memoryObject
}
```

MemoryStore is a thread-safe in-memory implementation of Store.

**Construtores:**

```go
func NewMemoryStore() *MemoryStore
```

- **Retornos:** `*MemoryStore`

NewMemoryStore creates a new empty MemoryStore.

**Métodos:**

```go
func (m *MemoryStore) Delete(ctx context.Context, key string) error
```

- **Parâmetros:** `ctx context.Context`, `key string`
- **Retornos:** `error`

Delete removes an object from memory.

```go
func (m *MemoryStore) Get(ctx context.Context, key string) (io.ReadCloser, ObjectInfo, error)
```

- **Parâmetros:** `ctx context.Context`, `key string`
- **Retornos:** `io.ReadCloser`, `ObjectInfo`, `error`

Get retrieves an object's content and metadata from memory.

```go
func (m *MemoryStore) List(ctx context.Context, prefix string) ([]ObjectInfo, error)
```

- **Parâmetros:** `ctx context.Context`, `prefix string`
- **Retornos:** `[]ObjectInfo`, `error`

List returns metadata for all objects whose key starts with prefix, sorted by key.

```go
func (m *MemoryStore) Put(ctx context.Context, key string, r io.Reader, opts PutOptions) (ObjectInfo, error)
```

- **Parâmetros:** `ctx context.Context`, `key string`, `r io.Reader`, `opts PutOptions`
- **Retornos:** `ObjectInfo`, `error`

Put stores an object in memory, computing its SHA-256 ETag and enforcing
PutOptions.MaxBytes when greater than zero.

```go
func (m *MemoryStore) Stat(ctx context.Context, key string) (ObjectInfo, error)
```

- **Parâmetros:** `ctx context.Context`, `key string`
- **Retornos:** `ObjectInfo`, `error`

Stat retrieves an object's metadata without reading its payload.

#### `type ObjectInfo` (struct)

```go
type ObjectInfo struct {
	Key         string            `json:"key"`
	Size        int64             `json:"size"`
	ContentType string            `json:"content_type,omitempty"`
	ETag        string            `json:"etag,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
	UpdatedAt   time.Time         `json:"updated_at"`
}
```

ObjectInfo describes metadata about a stored object.

**Campos:**

- `Key` (`string`) — tag ``json:"key"``
- `Size` (`int64`) — tag ``json:"size"``
- `ContentType` (`string`) — tag ``json:"content_type,omitempty"``
- `ETag` (`string`) — tag ``json:"etag,omitempty"``
- `Metadata` (`map[string]string`) — tag ``json:"metadata,omitempty"``
- `UpdatedAt` (`time.Time`) — tag ``json:"updated_at"``

**Métodos:**

```go
func (o ObjectInfo) Clone() ObjectInfo
```

- **Retornos:** `ObjectInfo`

Clone returns a defensive copy of ObjectInfo.

#### `type PutOptions` (struct)

```go
type PutOptions struct {
	ContentType string
	Metadata    map[string]string
	MaxBytes    int64
}
```

PutOptions configures optional attributes and limits when storing an object.

**Campos:**

- `ContentType` (`string`)
- `Metadata` (`map[string]string`)
- `MaxBytes` (`int64`)

#### `type Signer` (interface)

```go
type Signer interface {
	SignedURL(ctx context.Context, key string, method string, ttl time.Duration) (string, error)
}
```

Signer is an optional interface implemented by stores capable of issuing
pre-signed URLs for direct object access.

**Métodos da interface:**

- `SignedURL` (`func(ctx context.Context, key string, method string, ttl time.Duration) (string, error)`)

#### `type Store` (interface)

```go
type Store interface {
	Put(ctx context.Context, key string, r io.Reader, opts PutOptions) (ObjectInfo, error)
	Get(ctx context.Context, key string) (io.ReadCloser, ObjectInfo, error)
	Stat(ctx context.Context, key string) (ObjectInfo, error)
	Delete(ctx context.Context, key string) error
	List(ctx context.Context, prefix string) ([]ObjectInfo, error)
}
```

Store defines the core contract for object and file storage backends.

**Métodos da interface:**

- `Put` (`func(ctx context.Context, key string, r io.Reader, opts PutOptions) (ObjectInfo, error)`)
- `Get` (`func(ctx context.Context, key string) (io.ReadCloser, ObjectInfo, error)`)
- `Stat` (`func(ctx context.Context, key string) (ObjectInfo, error)`)
- `Delete` (`func(ctx context.Context, key string) error`)
- `List` (`func(ctx context.Context, prefix string) ([]ObjectInfo, error)`)

#### `type TenantStore` (struct)

```go
type TenantStore struct {
	store Store
}
```

TenantStore wraps a Store with fail-closed multi-tenant key isolation.
Every operation requires a valid tenant in ctx via tenant.FromContext and
namespaces keys under "<tenantID>/", stripping the prefix from responses.

**Construtores:**

```go
func NewTenantStore(store Store) *TenantStore
```

- **Parâmetros:** `store Store`
- **Retornos:** `*TenantStore`

NewTenantStore creates a fail-closed multi-tenant wrapper around store.

**Métodos:**

```go
func (t *TenantStore) Delete(ctx context.Context, key string) error
```

- **Parâmetros:** `ctx context.Context`, `key string`
- **Retornos:** `error`

Delete removes an object from the current tenant's namespace.

```go
func (t *TenantStore) Get(ctx context.Context, key string) (io.ReadCloser, ObjectInfo, error)
```

- **Parâmetros:** `ctx context.Context`, `key string`
- **Retornos:** `io.ReadCloser`, `ObjectInfo`, `error`

Get retrieves an object from the current tenant's namespace.

```go
func (t *TenantStore) List(ctx context.Context, prefix string) ([]ObjectInfo, error)
```

- **Parâmetros:** `ctx context.Context`, `prefix string`
- **Retornos:** `[]ObjectInfo`, `error`

List returns metadata for objects within the current tenant's namespace,
stripping the "<tenantID>/" prefix from each returned ObjectInfo.Key.

```go
func (t *TenantStore) Put(ctx context.Context, key string, r io.Reader, opts PutOptions) (ObjectInfo, error)
```

- **Parâmetros:** `ctx context.Context`, `key string`, `r io.Reader`, `opts PutOptions`
- **Retornos:** `ObjectInfo`, `error`

Put stores an object under the current tenant's namespace.

```go
func (t *TenantStore) SignedURL(ctx context.Context, key string, method string, ttl time.Duration) (string, error)
```

- **Parâmetros:** `ctx context.Context`, `key string`, `method string`, `ttl time.Duration`
- **Retornos:** `string`, `error`

SignedURL delegates URL signing to the underlying store when it implements
Signer, enforcing tenant isolation on the key.

```go
func (t *TenantStore) Stat(ctx context.Context, key string) (ObjectInfo, error)
```

- **Parâmetros:** `ctx context.Context`, `key string`
- **Retornos:** `ObjectInfo`, `error`

Stat retrieves object metadata from the current tenant's namespace.

