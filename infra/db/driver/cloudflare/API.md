# Referência Completa de API — `github.com/promovaweb/go-sdk/infra/db/driver/cloudflare`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 8 tipo(s), 3 função(ões), 17 método(s), 1 constante(s), 4 variável(is)

## Pacote `cloudflare`

```go
import "github.com/promovaweb/go-sdk/infra/db/driver/cloudflare"
```

Package cloudflare provides a pure-Go database/sql/driver and HTTP client
for Cloudflare D1 over the Cloudflare REST API, using only the Go standard
library (zero CGO, zero external dependencies).

### Constantes

- `DefaultBaseURL` = `"https://api.cloudflare.com/client/v4"`: DefaultBaseURL is the default Cloudflare API v4 base URL.

### Variáveis e Erros

- `ErrClosed`: ErrClosed is returned when an operation is attempted on a closed connection or statement.
- `ErrInvalidConfig`: ErrInvalidConfig is returned when required configuration fields are missing or invalid.
- `ErrTxActive`: ErrTxActive is returned when Begin/BeginTx is called while a transaction is already active.
- `ErrTxDone`: ErrTxDone is returned when Commit or Rollback is called on a finished transaction.

### Funções

```go
func OpenDB(cfg Config) (*sql.DB, error)
```

- **Parâmetros:** `cfg Config`
- **Retornos:** `*sql.DB`, `error`

OpenDB validates cfg and returns a *sql.DB backed by Cloudflare D1.

### Tipos

#### `type APIError` (struct)

```go
type APIError struct {
	StatusCode int
	Code       int
	Message    string
	Endpoint   string
}
```

APIError represents an error returned by the Cloudflare D1 REST API.
Sensitive credentials such as APIToken are always redacted from its fields.

**Campos:**

- `StatusCode` (`int`)
- `Code` (`int`)
- `Message` (`string`)
- `Endpoint` (`string`)

**Métodos:**

```go
func (e *APIError) Error() string
```

- **Retornos:** `string`

Error implements the error interface.

#### `type Client` (struct)

```go
type Client struct {
	accountID  string
	databaseID string
	apiToken   string
	baseURL    string
	httpClient *http.Client
	endpoint   string
}
```

Client is a concurrency-safe HTTP client for the Cloudflare D1 REST API.

**Construtores:**

```go
func NewClient(cfg Config) (*Client, error)
```

- **Parâmetros:** `cfg Config`
- **Retornos:** `*Client`, `error`

NewClient validates cfg and returns a new Cloudflare D1 HTTP Client.

**Métodos:**

```go
func (c *Client) Query(ctx context.Context, query string, params ...any) (*QueryResult, error)
```

- **Parâmetros:** `ctx context.Context`, `query string`, `params ...any`
- **Retornos:** `*QueryResult`, `error`

Query executes a SQL statement with optional positional parameters against
POST /accounts/{account_id}/d1/database/{database_id}/query.

#### `type Config` (struct)

```go
type Config struct {
	// AccountID is the Cloudflare account identifier (required).
	AccountID string

	// DatabaseID is the Cloudflare D1 database UUID (required).
	DatabaseID string

	// APIToken is the Cloudflare Bearer API token with D1 permissions (required).
	// It is automatically redacted from any error returned by this package.
	APIToken string

	// BaseURL overrides the Cloudflare API base URL.
	// Defaults to DefaultBaseURL ("https://api.cloudflare.com/client/v4").
	BaseURL string

	// HTTPClient is an optional *http.Client used for API requests.
	// When nil, a default client with a 30s timeout is created.
	HTTPClient *http.Client
}
```

Config holds the settings required to connect to a Cloudflare D1 database.

**Campos:**

- `AccountID` (`string`): AccountID is the Cloudflare account identifier (required).
- `DatabaseID` (`string`): DatabaseID is the Cloudflare D1 database UUID (required).
- `APIToken` (`string`): APIToken is the Cloudflare Bearer API token with D1 permissions (required).
- `BaseURL` (`string`): BaseURL overrides the Cloudflare API base URL.
- `HTTPClient` (`*http.Client`): HTTPClient is an optional *http.Client used for API requests.

#### `type Conn` (struct)

```go
type Conn struct {
	client *Client

	mu     sync.Mutex
	closed bool
	inTx   bool
}
```

Conn implements database/sql/driver.Conn and its context-aware extensions
over the Cloudflare D1 REST API.

**Métodos:**

```go
func (c *Conn) Begin() (driver.Tx, error)
```

- **Retornos:** `driver.Tx`, `error`

Begin starts a logical transaction on the connection.

Note: Cloudflare D1's HTTP REST API executes each statement in autocommit mode
and does not maintain server-side transaction state across HTTP requests.
Statements executed on the returned transaction are sent directly to D1,
ensuring full compatibility with db.Migrator and db.WithTx.

```go
func (c *Conn) BeginTx(ctx context.Context, _ driver.TxOptions) (driver.Tx, error)
```

- **Parâmetros:** `ctx context.Context`, `_ driver.TxOptions`
- **Retornos:** `driver.Tx`, `error`

BeginTx starts a logical transaction on the connection.

Note: Cloudflare D1's HTTP REST API executes each statement in autocommit mode
and does not maintain server-side transaction state across HTTP requests.
Statements executed inside the transaction are dispatched directly so callers
receive immediate RowsAffected, LastInsertId, and query results, remaining
compatible with db.Migrator and db.WithTx. Commit and Rollback finalize the
local transaction handle without issuing BEGIN/COMMIT/ROLLBACK SQL statements
rejected by the D1 HTTP endpoint.

```go
func (c *Conn) CheckNamedValue(nv *driver.NamedValue) error
```

- **Parâmetros:** `nv *driver.NamedValue`
- **Retornos:** `error`

CheckNamedValue validates and normalizes parameter values for Cloudflare D1.

```go
func (c *Conn) Close() error
```

- **Retornos:** `error`

Close marks the logical connection as closed.

```go
func (c *Conn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error)
```

- **Parâmetros:** `ctx context.Context`, `query string`, `args []driver.NamedValue`
- **Retornos:** `driver.Result`, `error`

ExecContext executes a statement that does not return rows.

```go
func (c *Conn) IsValid() bool
```

- **Retornos:** `bool`

IsValid implements driver.Validator.

```go
func (c *Conn) Ping(ctx context.Context) error
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `error`

Ping verifies connectivity with Cloudflare D1 by executing SELECT 1.

```go
func (c *Conn) Prepare(query string) (driver.Stmt, error)
```

- **Parâmetros:** `query string`
- **Retornos:** `driver.Stmt`, `error`

Prepare returns a prepared statement bound to this connection.

```go
func (c *Conn) PrepareContext(ctx context.Context, query string) (driver.Stmt, error)
```

- **Parâmetros:** `ctx context.Context`, `query string`
- **Retornos:** `driver.Stmt`, `error`

PrepareContext returns a prepared statement bound to this connection.

```go
func (c *Conn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error)
```

- **Parâmetros:** `ctx context.Context`, `query string`, `args []driver.NamedValue`
- **Retornos:** `driver.Rows`, `error`

QueryContext executes a query that returns rows.

```go
func (c *Conn) ResetSession(ctx context.Context) error
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `error`

ResetSession implements driver.SessionResetter.

#### `type Connector` (struct)

```go
type Connector struct {
	client *Client
	drv    *Driver
}
```

Connector implements database/sql/driver.Connector for Cloudflare D1.

**Construtores:**

```go
func NewConnector(cfg Config) (*Connector, error)
```

- **Parâmetros:** `cfg Config`
- **Retornos:** `*Connector`, `error`

NewConnector validates cfg and returns a driver.Connector ready for sql.OpenDB.

**Métodos:**

```go
func (c *Connector) Client() *Client
```

- **Retornos:** `*Client`

Client returns the underlying Cloudflare D1 HTTP Client.

```go
func (c *Connector) Connect(ctx context.Context) (driver.Conn, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `driver.Conn`, `error`

Connect returns a new logical connection backed by the Cloudflare D1 HTTP client.

```go
func (c *Connector) Driver() driver.Driver
```

- **Retornos:** `driver.Driver`

Driver returns the underlying Driver implementation.

#### `type Driver` (struct)

```go
type Driver struct{}
```

Driver implements database/sql/driver.Driver for Cloudflare D1.
Connections should be opened using OpenDB or NewConnector rather than sql.Open.

**Métodos:**

```go
func (d *Driver) Open(name string) (driver.Conn, error)
```

- **Parâmetros:** `name string`
- **Retornos:** `driver.Conn`, `error`

Open returns an error instructing callers to use OpenDB or NewConnector with a Config.

#### `type QueryMeta` (struct)

```go
type QueryMeta struct {
	ServedBy    string  `json:"served_by,omitempty"`
	Duration    float64 `json:"duration,omitempty"`
	Changes     int64   `json:"changes,omitempty"`
	LastRowID   int64   `json:"last_row_id,omitempty"`
	ChangedDB   bool    `json:"changed_db,omitempty"`
	SizeAfter   int64   `json:"size_after,omitempty"`
	RowsRead    int64   `json:"rows_read,omitempty"`
	RowsWritten int64   `json:"rows_written,omitempty"`
}
```

QueryMeta contains execution metadata returned by Cloudflare D1.

**Campos:**

- `ServedBy` (`string`) — tag ``json:"served_by,omitempty"``
- `Duration` (`float64`) — tag ``json:"duration,omitempty"``
- `Changes` (`int64`) — tag ``json:"changes,omitempty"``
- `LastRowID` (`int64`) — tag ``json:"last_row_id,omitempty"``
- `ChangedDB` (`bool`) — tag ``json:"changed_db,omitempty"``
- `SizeAfter` (`int64`) — tag ``json:"size_after,omitempty"``
- `RowsRead` (`int64`) — tag ``json:"rows_read,omitempty"``
- `RowsWritten` (`int64`) — tag ``json:"rows_written,omitempty"``

#### `type QueryResult` (struct)

```go
type QueryResult struct {
	// Columns lists column names in the exact order returned by Cloudflare D1.
	Columns []string

	// Results holds each returned row as a map of column name to Go value.
	Results []map[string]any

	// Meta contains statement execution metadata (changes, last_row_id, etc.).
	Meta QueryMeta

	// Success reports whether Cloudflare D1 marked the statement as successful.
	Success bool

	// rows stores values positionally aligned with Columns for database/sql scanning.
	rows [][]any
}
```

QueryResult holds the parsed result of a Cloudflare D1 query execution.

**Campos:**

- `Columns` (`[]string`): Columns lists column names in the exact order returned by Cloudflare D1.
- `Results` (`[]map[string]any`): Results holds each returned row as a map of column name to Go value.
- `Meta` (`QueryMeta`): Meta contains statement execution metadata (changes, last_row_id, etc.).
- `Success` (`bool`): Success reports whether Cloudflare D1 marked the statement as successful.

