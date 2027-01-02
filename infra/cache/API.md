# Referência Completa de API — `github.com/promovaweb/go-sdk/infra/cache`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 5 tipo(s), 8 função(ões), 13 método(s), 0 constante(s), 3 variável(is)

## Pacote `cache`

```go
import "github.com/promovaweb/go-sdk/infra/cache"
```

Package cache provides a standard-library-only caching abstraction with an
in-memory LRU/TTL store, tenant/service namespacing, and generic JSON helpers.

### Variáveis e Erros

- `ErrInvalidKey`: ErrInvalidKey is returned when a cache key is empty or contains only whitespace.
- `ErrInvalidNamespace`: ErrInvalidNamespace is returned when a namespace is empty, contains whitespace,
- `ErrNotFound`: ErrNotFound is returned when a key does not exist in the store or has expired.

### Funções

```go
func GetJSON[T any](ctx context.Context, store Store, key string) (T, error)
```

- **Parâmetros:** `ctx context.Context`, `store Store`, `key string`
- **Retornos:** `T`, `error`

GetJSON retrieves the raw bytes stored under key and unmarshals them into T.
It returns ErrNotFound if key does not exist or has expired.

```go
func Remember[T any](ctx context.Context, store Store, key string, ttl time.Duration, loader func(context.Context) (T, error)) (T, error)
```

- **Parâmetros:** `ctx context.Context`, `store Store`, `key string`, `ttl time.Duration`, `loader func(context.Context) (T, error)`
- **Retornos:** `T`, `error`

Remember returns the cached JSON value for key if present. On a cache miss
(ErrNotFound), it invokes loader, stores the returned value with ttl, and
returns it. If loader fails, the error is returned without populating the cache.

```go
func SetJSON[T any](ctx context.Context, store Store, key string, value T, ttl time.Duration) error
```

- **Parâmetros:** `ctx context.Context`, `store Store`, `key string`, `value T`, `ttl time.Duration`
- **Retornos:** `error`

SetJSON marshals value as JSON and stores it under key with the given ttl.

### Tipos

#### `type MemoryOption` (named)

```go
type MemoryOption func(*MemoryStore)
```

MemoryOption configures a MemoryStore created by NewMemoryStore.

**Construtores:**

```go
func WithClock(clock func() time.Time) MemoryOption
```

- **Parâmetros:** `clock func() time.Time`
- **Retornos:** `MemoryOption`

WithClock overrides the time source used for TTL calculations.
It is primarily intended for deterministic tests without time.Sleep.

```go
func WithDefaultTTL(ttl time.Duration) MemoryOption
```

- **Parâmetros:** `ttl time.Duration`
- **Retornos:** `MemoryOption`

WithDefaultTTL sets the fallback TTL used by Set when ttl <= 0.
Non-positive values disable the default TTL (entries do not expire unless
a positive ttl is passed to Set).

```go
func WithMaxEntries(max int) MemoryOption
```

- **Parâmetros:** `max int`
- **Retornos:** `MemoryOption`

WithMaxEntries sets the maximum number of entries held by the MemoryStore.
When the store is full, the least recently used entry is evicted.
Non-positive values disable the entry limit.

#### `type MemoryStore` (struct)

```go
type MemoryStore struct {
	mu         sync.RWMutex
	entries    map[string]*memoryEntry
	order      *list.List // front = most recently used, back = least recently used
	maxEntries int
	defaultTTL time.Duration
	now        func() time.Time

	hits      int64
	misses    int64
	evictions int64
}
```

MemoryStore is a concurrency-safe, in-memory implementation of Store with
TTL expiration, deterministic LRU eviction, and defensive byte copying.

**Construtores:**

```go
func NewMemoryStore(opts ...MemoryOption) *MemoryStore
```

- **Parâmetros:** `opts ...MemoryOption`
- **Retornos:** `*MemoryStore`

NewMemoryStore creates a new MemoryStore configured with the provided options.

**Métodos:**

```go
func (s *MemoryStore) Clear(ctx context.Context) error
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `error`

Clear removes all entries from the store.

```go
func (s *MemoryStore) Delete(ctx context.Context, key string) error
```

- **Parâmetros:** `ctx context.Context`, `key string`
- **Retornos:** `error`

Delete removes key from the store.

```go
func (s *MemoryStore) Get(ctx context.Context, key string) ([]byte, error)
```

- **Parâmetros:** `ctx context.Context`, `key string`
- **Retornos:** `[]byte`, `error`

Get retrieves a defensive copy of the value stored under key.

```go
func (s *MemoryStore) Has(ctx context.Context, key string) (bool, error)
```

- **Parâmetros:** `ctx context.Context`, `key string`
- **Retornos:** `bool`, `error`

Has reports whether key exists in the store and has not expired.

```go
func (s *MemoryStore) Set(ctx context.Context, key string, value []byte, ttl time.Duration) error
```

- **Parâmetros:** `ctx context.Context`, `key string`, `value []byte`, `ttl time.Duration`
- **Retornos:** `error`

Set stores a defensive copy of value under key with the specified ttl.
If ttl <= 0, the store's default TTL is applied when configured.

```go
func (s *MemoryStore) Stats() Stats
```

- **Retornos:** `Stats`

Stats returns a snapshot of the store's hit, miss, eviction, and entry counts.

```go
func (s *MemoryStore) Sweep() int
```

- **Retornos:** `int`

Sweep removes all expired entries from the store and returns the number of
entries removed.

#### `type NamespacedStore` (struct)

```go
type NamespacedStore struct {
	store     Store
	namespace string
	prefix    string
}
```

NamespacedStore wraps a Store and prefixes every key with "<namespace>:"
to isolate cache entries per tenant, service, or domain.

**Construtores:**

```go
func NewNamespace(store Store, namespace string) (*NamespacedStore, error)
```

- **Parâmetros:** `store Store`, `namespace string`
- **Retornos:** `*NamespacedStore`, `error`

NewNamespace creates a NamespacedStore backed by store using the given namespace.
It returns ErrInvalidNamespace if namespace is empty, contains whitespace, or
contains the ':' separator.

**Métodos:**

```go
func (n *NamespacedStore) Clear(ctx context.Context) error
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `error`

Clear clears the underlying store.

```go
func (n *NamespacedStore) Delete(ctx context.Context, key string) error
```

- **Parâmetros:** `ctx context.Context`, `key string`
- **Retornos:** `error`

Delete removes "<namespace>:<key>" from the underlying store.

```go
func (n *NamespacedStore) Get(ctx context.Context, key string) ([]byte, error)
```

- **Parâmetros:** `ctx context.Context`, `key string`
- **Retornos:** `[]byte`, `error`

Get retrieves the value stored under "<namespace>:<key>".

```go
func (n *NamespacedStore) Has(ctx context.Context, key string) (bool, error)
```

- **Parâmetros:** `ctx context.Context`, `key string`
- **Retornos:** `bool`, `error`

Has reports whether "<namespace>:<key>" exists in the underlying store.

```go
func (n *NamespacedStore) Namespace() string
```

- **Retornos:** `string`

Namespace returns the namespace name configured on this store.

```go
func (n *NamespacedStore) Set(ctx context.Context, key string, value []byte, ttl time.Duration) error
```

- **Parâmetros:** `ctx context.Context`, `key string`, `value []byte`, `ttl time.Duration`
- **Retornos:** `error`

Set stores value under "<namespace>:<key>" with the given ttl.

#### `type Stats` (struct)

```go
type Stats struct {
	Hits      int64
	Misses    int64
	Evictions int64
	Entries   int
}
```

Stats holds runtime counters for a MemoryStore.

**Campos:**

- `Hits` (`int64`)
- `Misses` (`int64`)
- `Evictions` (`int64`)
- `Entries` (`int`)

#### `type Store` (interface)

```go
type Store interface {
	// Get retrieves the value stored under key.
	// It returns ErrNotFound when the key is missing or expired.
	Get(ctx context.Context, key string) ([]byte, error)

	// Set stores value under key with the given time-to-live duration.
	// A non-positive ttl uses the store's default TTL or stores without expiration.
	Set(ctx context.Context, key string, value []byte, ttl time.Duration) error

	// Delete removes key from the store. Deleting a missing key is a no-op.
	Delete(ctx context.Context, key string) error

	// Has reports whether key exists in the store and has not expired.
	Has(ctx context.Context, key string) (bool, error)

	// Clear removes all entries from the store.
	Clear(ctx context.Context) error
}
```

Store defines a minimal, backend-agnostic key-value cache interface.

**Métodos da interface:**

- `Get` (`func(ctx context.Context, key string) ([]byte, error)`): Get retrieves the value stored under key.
- `Set` (`func(ctx context.Context, key string, value []byte, ttl time.Duration) error`): Set stores value under key with the given time-to-live duration.
- `Delete` (`func(ctx context.Context, key string) error`): Delete removes key from the store. Deleting a missing key is a no-op.
- `Has` (`func(ctx context.Context, key string) (bool, error)`): Has reports whether key exists in the store and has not expired.
- `Clear` (`func(ctx context.Context) error`): Clear removes all entries from the store.

