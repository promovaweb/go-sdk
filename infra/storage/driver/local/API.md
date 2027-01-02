# Referência Completa de API — `github.com/promovaweb/go-sdk/infra/storage/driver/local`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 1 tipo(s), 1 função(ões), 7 método(s), 0 constante(s), 1 variável(is)

## Pacote `local`

```go
import "github.com/promovaweb/go-sdk/infra/storage/driver/local"
```

Package local provides a local filesystem implementation of storage.Store
with strict path traversal protection, atomic writes, automatic directory
creation, and extension-based Content-Type detection.

### Variáveis e Erros

- `ErrInvalidRoot`: ErrInvalidRoot indicates that the root directory provided to New is empty or invalid.

### Tipos

#### `type Store` (struct)

```go
type Store struct {
	mu   sync.RWMutex
	root string
}
```

Store implements storage.Store backed by a local filesystem directory.

**Construtores:**

```go
func New(rootDir string) (*Store, error)
```

- **Parâmetros:** `rootDir string`
- **Retornos:** `*Store`, `error`

New creates a new local filesystem Store rooted at rootDir.
The root directory is created automatically if it does not exist.

**Métodos:**

```go
func (s *Store) Delete(ctx context.Context, key string) error
```

- **Parâmetros:** `ctx context.Context`, `key string`
- **Retornos:** `error`

Delete removes an object from the local filesystem.

```go
func (s *Store) Exists(ctx context.Context, key string) (bool, error)
```

- **Parâmetros:** `ctx context.Context`, `key string`
- **Retornos:** `bool`, `error`

Exists reports whether an object exists at the given key.

```go
func (s *Store) Get(ctx context.Context, key string) (io.ReadCloser, storage.ObjectInfo, error)
```

- **Parâmetros:** `ctx context.Context`, `key string`
- **Retornos:** `io.ReadCloser`, `storage.ObjectInfo`, `error`

Get opens an object for reading and returns its stream and metadata.

```go
func (s *Store) List(ctx context.Context, prefix string) ([]storage.ObjectInfo, error)
```

- **Parâmetros:** `ctx context.Context`, `prefix string`
- **Retornos:** `[]storage.ObjectInfo`, `error`

List returns metadata for all objects whose key starts with prefix, sorted by key.

```go
func (s *Store) Put(ctx context.Context, key string, r io.Reader, opts storage.PutOptions) (storage.ObjectInfo, error)
```

- **Parâmetros:** `ctx context.Context`, `key string`, `r io.Reader`, `opts storage.PutOptions`
- **Retornos:** `storage.ObjectInfo`, `error`

Put writes an object atomically to the local filesystem using a temporary
file in the destination directory followed by os.Rename.

```go
func (s *Store) Root() string
```

- **Retornos:** `string`

Root returns the canonical absolute path of the store root directory.

```go
func (s *Store) Stat(ctx context.Context, key string) (storage.ObjectInfo, error)
```

- **Parâmetros:** `ctx context.Context`, `key string`
- **Retornos:** `storage.ObjectInfo`, `error`

Stat returns metadata for an object without returning its content stream.

