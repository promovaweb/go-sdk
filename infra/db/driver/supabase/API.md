# Referência Completa de API — `github.com/promovaweb/go-sdk/infra/db/driver/supabase`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 7 tipo(s), 6 função(ões), 20 método(s), 0 constante(s), 11 variável(is)

## Pacote `supabase`

```go
import "github.com/promovaweb/go-sdk/infra/db/driver/supabase"
```

### Variáveis e Erros

- `ErrInvalidMode`: ErrInvalidMode indica um modo de conexão Postgres inválido.
- `ErrInvalidProjectURL`: ErrInvalidProjectURL indica que ProjectURL não é uma URL HTTP/HTTPS válida.
- `ErrMissingAPIKey`: ErrMissingAPIKey indica que APIKey não foi informada em APIConfig.
- `ErrMissingDriverName`: ErrMissingDriverName indica que driverName está vazio em OpenPostgres.
- `ErrMissingFilters`: ErrMissingFilters indica que Update ou Delete foi chamado sem filtros (proteção fail-closed).
- `ErrMissingFunction`: ErrMissingFunction indica que o nome da função RPC está vazio.
- `ErrMissingPassword`: ErrMissingPassword indica que Password não foi informada em PostgresConfig.
- `ErrMissingPoolerHost`: ErrMissingPoolerHost indica que PoolerHost não foi informado nos modos Supavisor Pooler.
- `ErrMissingProjectRef`: ErrMissingProjectRef indica que ProjectRef não foi informado no modo direto.
- `ErrMissingProjectURL`: ErrMissingProjectURL indica que nem ProjectURL nem ProjectRef foram informados em APIConfig.
- `ErrMissingTable`: ErrMissingTable indica que o nome da tabela está vazio.

### Funções

```go
func OpenPostgres(driverName string, cfg PostgresConfig) (*sql.DB, error)
```

- **Parâmetros:** `driverName string`, `cfg PostgresConfig`
- **Retornos:** `*sql.DB`, `error`

OpenPostgres monta a DSN a partir de cfg e abre um *sql.DB usando o driver informado
(por exemplo "pgx", "postgres" do lib/pq ou um driver registrado para testes).
O *sql.DB retornado é compatível com db.Migrator, db.WithTx e db.HealthCheck.

### Tipos

#### `type APIConfig` (struct)

```go
type APIConfig struct {
	// ProjectURL é a URL base do projeto (ex.: "https://xyz.supabase.co").
	// Opcional quando ProjectRef é informado.
	ProjectURL string
	// ProjectRef é o identificador do projeto Supabase, convertido em "https://<ref>.supabase.co"
	// quando ProjectURL está vazio.
	ProjectRef string
	// APIKey é a chave anon ou service_role do projeto (obrigatória).
	APIKey string
	// BearerToken é o token JWT opcional para autenticação por usuário (RLS).
	// Quando vazio, utiliza APIKey como Bearer token.
	BearerToken string
	// Schema define o schema Postgres alvo nos headers Accept-Profile e Content-Profile (padrão: "public").
	Schema string
	// HTTPClient permite injetar um *http.Client customizado.
	HTTPClient *http.Client
}
```

APIConfig configura o cliente HTTP para a Supabase Data API (PostgREST).

**Campos:**

- `ProjectURL` (`string`): ProjectURL é a URL base do projeto (ex.: "https://xyz.supabase.co").
- `ProjectRef` (`string`): ProjectRef é o identificador do projeto Supabase, convertido em "https://<ref>.supabase.co"
- `APIKey` (`string`): APIKey é a chave anon ou service_role do projeto (obrigatória).
- `BearerToken` (`string`): BearerToken é o token JWT opcional para autenticação por usuário (RLS).
- `Schema` (`string`): Schema define o schema Postgres alvo nos headers Accept-Profile e Content-Profile (padrão: "public").
- `HTTPClient` (`*http.Client`): HTTPClient permite injetar um *http.Client customizado.

#### `type APIError` (struct)

```go
type APIError struct {
	StatusCode int
	Code       string
	Message    string
	Details    string
	Hint       string
	Body       string
}
```

APIError representa um erro retornado pela Data API / PostgREST do Supabase,
com redação automática de segredos (APIKey e BearerToken).

**Campos:**

- `StatusCode` (`int`)
- `Code` (`string`)
- `Message` (`string`)
- `Details` (`string`)
- `Hint` (`string`)
- `Body` (`string`)

**Métodos:**

```go
func (e *APIError) Error() string
```

- **Retornos:** `string`

Error implementa a interface error.

#### `type Client` (struct)

```go
type Client struct {
	baseURL     string
	apiKey      string
	bearerToken string
	schema      string
	httpClient  *http.Client
}
```

Client acessa a Supabase Data API (PostgREST) usando apenas net/http da biblioteca padrão.
É seguro para uso concorrente por múltiplas goroutines.

**Construtores:**

```go
func NewClient(cfg APIConfig, opts ...Option) (*Client, error)
```

- **Parâmetros:** `cfg APIConfig`, `opts ...Option`
- **Retornos:** `*Client`, `error`

NewClient cria e valida um novo cliente para a Supabase Data API (PostgREST).

**Métodos:**

```go
func (c *Client) Delete(ctx context.Context, table string, filters map[string]string) error
```

- **Parâmetros:** `ctx context.Context`, `table string`, `filters map[string]string`
- **Retornos:** `error`

Delete remove registros que correspondem aos filtros informados (fail-closed: exige ao menos 1 filtro).
Cada valor em filters sem prefixo de operador PostgREST recebe "eq." automaticamente.

```go
func (c *Client) From(table string) *QueryBuilder
```

- **Parâmetros:** `table string`
- **Retornos:** `*QueryBuilder`

From inicia um QueryBuilder para consultas SELECT na tabela informada.

```go
func (c *Client) Insert(ctx context.Context, table string, body any, out any) error
```

- **Parâmetros:** `ctx context.Context`, `table string`, `body any`, `out any`
- **Retornos:** `error`

Insert insere um registro ou lote de registros na tabela informada com Prefer: return=representation.

```go
func (c *Client) RPC(ctx context.Context, fn string, params any, out any) error
```

- **Parâmetros:** `ctx context.Context`, `fn string`, `params any`, `out any`
- **Retornos:** `error`

RPC invoca uma função Postgres exposta via PostgREST em POST /rest/v1/rpc/<fn>.

```go
func (c *Client) Update(ctx context.Context, table string, filters map[string]string, body any, out any) error
```

- **Parâmetros:** `ctx context.Context`, `table string`, `filters map[string]string`, `body any`, `out any`
- **Retornos:** `error`

Update atualiza registros que correspondem aos filtros informados (fail-closed: exige ao menos 1 filtro).
Cada valor em filters sem prefixo de operador PostgREST (como "eq.", "gt.", "in.") recebe "eq." automaticamente.

```go
func (c *Client) WithUserJWT(token string) *Client
```

- **Parâmetros:** `token string`
- **Retornos:** `*Client`

WithUserJWT retorna uma cópia leve do Client autenticada com o JWT do usuário final,
preservando APIKey, schema e HTTPClient para respeitar políticas de Row Level Security (RLS).
Se token estiver vazio, a cópia utiliza APIKey como Bearer token.

#### `type ConnectionMode` (named)

```go
type ConnectionMode string
```

ConnectionMode define como a aplicação se conecta ao Postgres do Supabase.

#### `type Option` (named)

```go
type Option func(*Client)
```

Option customiza o Client durante a criação via NewClient.

**Construtores:**

```go
func WithBearerToken(token string) Option
```

- **Parâmetros:** `token string`
- **Retornos:** `Option`

WithBearerToken define o Bearer token inicial (por exemplo JWT de usuário para RLS).

```go
func WithHTTPClient(hc *http.Client) Option
```

- **Parâmetros:** `hc *http.Client`
- **Retornos:** `Option`

WithHTTPClient define o *http.Client usado pelo Client.

```go
func WithSchema(schema string) Option
```

- **Parâmetros:** `schema string`
- **Retornos:** `Option`

WithSchema define o schema Postgres enviado em Accept-Profile e Content-Profile.

```go
func WithTimeout(d time.Duration) Option
```

- **Parâmetros:** `d time.Duration`
- **Retornos:** `Option`

WithTimeout ajusta o timeout do *http.Client do Client.

#### `type PostgresConfig` (struct)

```go
type PostgresConfig struct {
	// Mode define o modo de conexão (padrão: ModeDirect).
	Mode ConnectionMode
	// ProjectRef é o identificador do projeto Supabase (obrigatório em ModeDirect e usado
	// como sufixo padrão do usuário postgres.<project_ref> nos modos pooler quando User é vazio).
	ProjectRef string
	// PoolerHost é o hostname do Supavisor Pooler (obrigatório em ModeSessionPooler e ModeTransactionPooler).
	PoolerHost string
	// Port sobrescreve a porta padrão (5432 em Direct/SessionPooler, 6543 em TransactionPooler).
	Port int
	// User define o usuário Postgres. Quando vazio, usa "postgres" no modo direto ou
	// "postgres.<project_ref>" nos modos pooler quando ProjectRef é informado.
	User string
	// Password define a senha do banco (obrigatória).
	Password string
	// Database define o nome do banco (padrão: "postgres").
	Database string
	// SSLMode define o parâmetro sslmode (padrão: "require").
	SSLMode string
	// ApplicationName define opcionalmente application_name na query string.
	ApplicationName string
	// Params permite parâmetros extras na query string da DSN.
	Params map[string]string
}
```

PostgresConfig configura a montagem de DSN e abertura de conexões Postgres no Supabase.

**Campos:**

- `Mode` (`ConnectionMode`): Mode define o modo de conexão (padrão: ModeDirect).
- `ProjectRef` (`string`): ProjectRef é o identificador do projeto Supabase (obrigatório em ModeDirect e usado
- `PoolerHost` (`string`): PoolerHost é o hostname do Supavisor Pooler (obrigatório em ModeSessionPooler e ModeTransactionPooler).
- `Port` (`int`): Port sobrescreve a porta padrão (5432 em Direct/SessionPooler, 6543 em TransactionPooler).
- `User` (`string`): User define o usuário Postgres. Quando vazio, usa "postgres" no modo direto ou
- `Password` (`string`): Password define a senha do banco (obrigatória).
- `Database` (`string`): Database define o nome do banco (padrão: "postgres").
- `SSLMode` (`string`): SSLMode define o parâmetro sslmode (padrão: "require").
- `ApplicationName` (`string`): ApplicationName define opcionalmente application_name na query string.
- `Params` (`map[string]string`): Params permite parâmetros extras na query string da DSN.

**Métodos:**

```go
func (c PostgresConfig) BuildDSN() (string, error)
```

- **Retornos:** `string`, `error`

BuildDSN valida a configuração e retorna a URI Postgres com escaping seguro de usuário e senha.

```go
func (c PostgresConfig) RedactedDSN() string
```

- **Retornos:** `string`

RedactedDSN retorna a URI Postgres equivalente com a senha substituída por REDACTED.
Retorna string vazia caso a configuração esteja incompleta ou inválida.

#### `type QueryBuilder` (struct)

```go
type QueryBuilder struct {
	client    *Client
	table     string
	selectCol string
	filters   []queryFilter
	orders    []queryOrder
	limit     *int
	offset    *int
}
```

QueryBuilder constrói consultas SELECT contra a Supabase Data API (PostgREST).

**Métodos:**

```go
func (q *QueryBuilder) Eq(col, val string) *QueryBuilder
```

- **Parâmetros:** `col string`, `val string`
- **Retornos:** `*QueryBuilder`

Eq adiciona o filtro col=eq.<val>.

```go
func (q *QueryBuilder) Execute(ctx context.Context, out any) error
```

- **Parâmetros:** `ctx context.Context`, `out any`
- **Retornos:** `error`

Execute envia a consulta GET /rest/v1/<table> e decodifica o JSON resultante em out.

```go
func (q *QueryBuilder) Gt(col, val string) *QueryBuilder
```

- **Parâmetros:** `col string`, `val string`
- **Retornos:** `*QueryBuilder`

Gt adiciona o filtro col=gt.<val>.

```go
func (q *QueryBuilder) Gte(col, val string) *QueryBuilder
```

- **Parâmetros:** `col string`, `val string`
- **Retornos:** `*QueryBuilder`

Gte adiciona o filtro col=gte.<val>.

```go
func (q *QueryBuilder) Limit(n int) *QueryBuilder
```

- **Parâmetros:** `n int`
- **Retornos:** `*QueryBuilder`

Limit define o limite máximo de linhas retornadas.

```go
func (q *QueryBuilder) Lt(col, val string) *QueryBuilder
```

- **Parâmetros:** `col string`, `val string`
- **Retornos:** `*QueryBuilder`

Lt adiciona o filtro col=lt.<val>.

```go
func (q *QueryBuilder) Lte(col, val string) *QueryBuilder
```

- **Parâmetros:** `col string`, `val string`
- **Retornos:** `*QueryBuilder`

Lte adiciona o filtro col=lte.<val>.

```go
func (q *QueryBuilder) Neq(col, val string) *QueryBuilder
```

- **Parâmetros:** `col string`, `val string`
- **Retornos:** `*QueryBuilder`

Neq adiciona o filtro col=neq.<val>.

```go
func (q *QueryBuilder) Offset(n int) *QueryBuilder
```

- **Parâmetros:** `n int`
- **Retornos:** `*QueryBuilder`

Offset define o deslocamento inicial para paginação.

```go
func (q *QueryBuilder) Order(col string, desc bool) *QueryBuilder
```

- **Parâmetros:** `col string`, `desc bool`
- **Retornos:** `*QueryBuilder`

Order adiciona ordenação por coluna (ascendente quando desc=false, descendente quando desc=true).

```go
func (q *QueryBuilder) Select(cols string) *QueryBuilder
```

- **Parâmetros:** `cols string`
- **Retornos:** `*QueryBuilder`

Select define as colunas retornadas (ex.: "*", "id,name,email").

