# Referência Completa de API — `github.com/promovaweb/go-sdk/core/config`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 7 tipo(s), 11 função(ões), 18 método(s), 2 constante(s), 5 variável(is)

## Pacote `config`

```go
import "github.com/promovaweb/go-sdk/core/config"
```

Package config provides layered configuration management with deterministic
precedence (defaults -> .env -> environment variables -> per-tenant DB overrides),
schema validation, typed readers, and secret redaction.

### Constantes

- `DefaultTableName` = `"config_overrides"`: DefaultTableName is the default SQL table used by SQLStore.
- `RedactedValue` = `"[REDACTED]"`: RedactedValue is the placeholder used in Snapshot for keys marked as Secret.

### Variáveis e Erros

- `ErrInvalidDotEnv`: ErrInvalidDotEnv indicates a syntax error while parsing a .env stream.
- `ErrInvalidKey`: ErrInvalidKey indicates a key name is empty or invalid.
- `ErrInvalidValue`: ErrInvalidValue indicates a value could not be parsed into the requested type.
- `ErrKeyNotFound`: ErrKeyNotFound indicates a requested key is not present in any layer.
- `ErrMissingRequired`: ErrMissingRequired indicates one or more required schema keys have no value.

### Funções

```go
func ParseDotEnv(r io.Reader) (map[string]string, error)
```

- **Parâmetros:** `r io.Reader`
- **Retornos:** `map[string]string`, `error`

ParseDotEnv parses a .env formatted stream into a key-value map.

Supported syntax:
  - Blank lines and lines starting with '#' are ignored.
  - Optional leading "export " prefix.
  - Leading and trailing whitespace around keys and unquoted values is trimmed.
  - Single-quoted values ('...') are taken literally (no escape expansion).
  - Double-quoted values ("...") expand \n, \r, \t, \" and \\.
  - Inline comments (# ...) are stripped for unquoted values and after closing quotes.

### Tipos

#### `type Config` (struct)

```go
type Config struct {
	schema map[string]KeySpec
	dotEnv map[string]string
	env    map[string]string
	store  Store
}
```

Config resolves configuration values across all layers in deterministic order:

 1. Schema defaults (lowest priority)
 2. .env files / readers
 3. Environment variables (os.Environ or WithEnvMap)
 4. Per-tenant overrides from Store (highest priority, when tenant is in ctx)

**Construtores:**

```go
func New(opts ...Option) (*Config, error)
```

- **Parâmetros:** `opts ...Option`
- **Retornos:** `*Config`, `error`

New constructs and loads a Config using the provided options.

**Métodos:**

```go
func (c *Config) Bool(ctx context.Context, key string) (bool, error)
```

- **Parâmetros:** `ctx context.Context`, `key string`
- **Retornos:** `bool`, `error`

Bool returns the resolved value for key parsed as a boolean.

```go
func (c *Config) Duration(ctx context.Context, key string) (time.Duration, error)
```

- **Parâmetros:** `ctx context.Context`, `key string`
- **Retornos:** `time.Duration`, `error`

Duration returns the resolved value for key parsed as a time.Duration.

```go
func (c *Config) Int(ctx context.Context, key string) (int, error)
```

- **Parâmetros:** `ctx context.Context`, `key string`
- **Retornos:** `int`, `error`

Int returns the resolved value for key parsed as an integer.

```go
func (c *Config) Lookup(ctx context.Context, key string) (string, bool, error)
```

- **Parâmetros:** `ctx context.Context`, `key string`
- **Retornos:** `string`, `bool`, `error`

Lookup resolves key across all layers in descending priority order:
tenant Store -> environment -> .env -> schema default.

```go
func (c *Config) Slice(ctx context.Context, key string) ([]string, error)
```

- **Parâmetros:** `ctx context.Context`, `key string`
- **Retornos:** `[]string`, `error`

Slice returns the resolved value for key split by commas, trimming whitespace
and omitting empty items.

```go
func (c *Config) Snapshot(ctx context.Context) (map[string]string, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `map[string]string`, `error`

Snapshot returns a map of all effective key-value pairs resolved for ctx.
Any key declared with Secret: true in the schema is automatically replaced
with RedactedValue ("[REDACTED]").

```go
func (c *Config) String(ctx context.Context, key string) (string, error)
```

- **Parâmetros:** `ctx context.Context`, `key string`
- **Retornos:** `string`, `error`

String returns the resolved string value for key, or ErrKeyNotFound if absent.

```go
func (c *Config) Validate(ctx context.Context) error
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `error`

Validate verifies that every KeySpec marked as Required resolves to a non-empty value.
Returns an error wrapping ErrMissingRequired if any required key is missing.

#### `type KeySpec` (struct)

```go
type KeySpec struct {
	Key         string
	Default     string
	Required    bool
	Secret      bool
	Description string
}
```

KeySpec declares metadata and constraints for a configuration key.

**Campos:**

- `Key` (`string`)
- `Default` (`string`)
- `Required` (`bool`)
- `Secret` (`bool`)
- `Description` (`string`)

#### `type Loader` (struct)

```go
type Loader struct {
	specs         []KeySpec
	dotEnvReaders []io.Reader
	dotEnvFiles   []dotEnvFileSpec
	envMap        map[string]string
	useCustomEnv  bool
	store         Store
}
```

Loader builds a Config from layered sources.

**Construtores:**

```go
func NewLoader(opts ...Option) *Loader
```

- **Parâmetros:** `opts ...Option`
- **Retornos:** `*Loader`

NewLoader creates a Loader configured with opts.

**Métodos:**

```go
func (l *Loader) Load() (*Config, error)
```

- **Retornos:** `*Config`, `error`

Load parses all static layers (schema, .env, environment) and returns a ready Config.

#### `type MemoryStore` (struct)

```go
type MemoryStore struct {
	mu   sync.RWMutex
	data map[string]map[string]string
}
```

MemoryStore is an in-memory, concurrency-safe implementation of Store.

**Construtores:**

```go
func NewMemoryStore() *MemoryStore
```

- **Retornos:** `*MemoryStore`

NewMemoryStore creates an empty MemoryStore.

**Métodos:**

```go
func (s *MemoryStore) Delete(ctx context.Context, tenantID, key string) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `key string`
- **Retornos:** `error`

Delete removes the override for tenantID and key.

```go
func (s *MemoryStore) Get(ctx context.Context, tenantID, key string) (string, bool, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `key string`
- **Retornos:** `string`, `bool`, `error`

Get retrieves the override value for tenantID and key.

```go
func (s *MemoryStore) List(ctx context.Context, tenantID string) (map[string]string, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`
- **Retornos:** `map[string]string`, `error`

List returns a defensive copy of all overrides for tenantID.

```go
func (s *MemoryStore) Set(ctx context.Context, tenantID, key, value string) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `key string`, `value string`
- **Retornos:** `error`

Set creates or updates the override value for tenantID and key.

#### `type Option` (named)

```go
type Option func(*Loader)
```

Option configures a Loader or Config instance.

**Construtores:**

```go
func WithDotEnv(r io.Reader) Option
```

- **Parâmetros:** `r io.Reader`
- **Retornos:** `Option`

WithDotEnv adds an io.Reader containing .env formatted entries.

```go
func WithDotEnvFile(path string) Option
```

- **Parâmetros:** `path string`
- **Retornos:** `Option`

WithDotEnvFile loads .env entries from a file path. If the file does not exist,
Load returns an error.

```go
func WithEnvMap(env map[string]string) Option
```

- **Parâmetros:** `env map[string]string`
- **Retornos:** `Option`

WithEnvMap injects an explicit environment variable map instead of reading os.Environ().
Useful for 100% isolated offline tests.

```go
func WithOptionalDotEnvFile(path string) Option
```

- **Parâmetros:** `path string`
- **Retornos:** `Option`

WithOptionalDotEnvFile loads .env entries from a file path, ignoring os.ErrNotExist.

```go
func WithSchema(specs ...KeySpec) Option
```

- **Parâmetros:** `specs ...KeySpec`
- **Retornos:** `Option`

WithSchema registers one or more KeySpec definitions.

```go
func WithStore(store Store) Option
```

- **Parâmetros:** `store Store`
- **Retornos:** `Option`

WithStore configures the dynamic per-tenant override Store.

#### `type SQLStore` (struct)

```go
type SQLStore struct {
	db    *sql.DB
	table string
}
```

SQLStore persists per-tenant configuration overrides in a *sql.DB database.

**Construtores:**

```go
func NewSQLStore(db *sql.DB, tableName string) (*SQLStore, error)
```

- **Parâmetros:** `db *sql.DB`, `tableName string`
- **Retornos:** `*SQLStore`, `error`

NewSQLStore creates a SQLStore backed by db using tableName (or DefaultTableName if empty).

**Métodos:**

```go
func (s *SQLStore) Delete(ctx context.Context, tenantID, key string) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `key string`
- **Retornos:** `error`

Delete removes the override for tenantID and key from SQL.

```go
func (s *SQLStore) EnsureSchema(ctx context.Context) error
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `error`

EnsureSchema creates the overrides table if it does not already exist.

```go
func (s *SQLStore) Get(ctx context.Context, tenantID, key string) (string, bool, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `key string`
- **Retornos:** `string`, `bool`, `error`

Get retrieves the override value for tenantID and key from SQL.

```go
func (s *SQLStore) List(ctx context.Context, tenantID string) (map[string]string, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`
- **Retornos:** `map[string]string`, `error`

List returns all overrides for tenantID from SQL.

```go
func (s *SQLStore) Set(ctx context.Context, tenantID, key, value string) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `key string`, `value string`
- **Retornos:** `error`

Set inserts or updates the override value for tenantID and key in SQL.

#### `type Store` (interface)

```go
type Store interface {
	Get(ctx context.Context, tenantID, key string) (string, bool, error)
	Set(ctx context.Context, tenantID, key, value string) error
	Delete(ctx context.Context, tenantID, key string) error
	List(ctx context.Context, tenantID string) (map[string]string, error)
}
```

Store persists dynamic per-tenant configuration overrides.

**Métodos da interface:**

- `Get` (`func(ctx context.Context, tenantID, key string) (string, bool, error)`)
- `Set` (`func(ctx context.Context, tenantID, key, value string) error`)
- `Delete` (`func(ctx context.Context, tenantID, key string) error`)
- `List` (`func(ctx context.Context, tenantID string) (map[string]string, error)`)

