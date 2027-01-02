# Referência Completa de API — `github.com/promovaweb/go-sdk/core/slug`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 12 tipo(s), 24 função(ões), 8 método(s), 1 constante(s), 5 variável(is)

## Pacote `slug`

```go
import "github.com/promovaweb/go-sdk/core/slug"
```

Package slug fornece um framework completo de geração, validação, unicidade
e histórico de slugs em Go puro (apenas biblioteca padrão).

Principais recursos:
  - Transliteração PT-BR e Unicode/Latin para slugs amigáveis a URLs;
  - Modos de geração: texto (ModeText), texto com sufixo aleatório
    (ModeTextWithSuffix) e códigos curtos aleatórios (ModeRandom / ShortID);
  - Lista padrão e customizável de palavras reservadas;
  - Unicidade plugável via interface Checker, CheckerFunc e SQLChecker com
    proteção estrita contra SQL injection;
  - Histórico de slugs (HistoryStore e MemoryHistoryStore) para suporte a
    redirecionamentos HTTP 301 em cadeias de renomeações.

### Constantes

- `DefaultAlphabet` = `"23456789abcdefghjkmnpqrstuvwxyz"`: DefaultAlphabet é o alfabeto padrão para códigos curtos aleatórios,

### Variáveis e Erros

- `ErrEmptySlug`: ErrEmptySlug indica que o slug gerado ou informado está vazio.
- `ErrInvalidIdentifier`: ErrInvalidIdentifier indica que um identificador SQL (tabela ou coluna)
- `ErrInvalidSlug`: ErrInvalidSlug indica que o slug não atende às regras de formato ou tamanho.
- `ErrMaxAttemptsExceeded`: ErrMaxAttemptsExceeded indica que o limite de tentativas para encontrar
- `ErrReservedSlug`: ErrReservedSlug indica que o slug corresponde a uma palavra reservada.

### Funções

```go
func DefaultReserved() []string
```

- **Retornos:** `[]string`

DefaultReserved retorna uma cópia da lista padrão de palavras reservadas.

```go
func IsValid(s string, opts ...Option) bool
```

- **Parâmetros:** `s string`, `opts ...Option`
- **Retornos:** `bool`

IsValid retorna true se s passar por Validate com as opções informadas.

```go
func RandomCode(length int, alphabet string) (string, error)
```

- **Parâmetros:** `length int`, `alphabet string`
- **Retornos:** `string`, `error`

RandomCode gera um código aleatório criptograficamente seguro usando crypto/rand.
Se alphabet for vazio, usa DefaultAlphabet.

```go
func Slugify(input string, opts ...Option) string
```

- **Parâmetros:** `input string`, `opts ...Option`
- **Retornos:** `string`

Slugify converte uma string arbitrária em um slug limpo compatível com URLs,
aplicando transliteração PT-BR/Latin, separador configurável e truncamento
inteligente em MaxLength.

```go
func Validate(s string, opts ...Option) error
```

- **Parâmetros:** `s string`, `opts ...Option`
- **Retornos:** `error`

Validate valida formato, tamanho mínimo/máximo e palavras reservadas de um slug.

### Tipos

#### `type Checker` (interface)

```go
type Checker interface {
	Exists(ctx context.Context, slug string) (bool, error)
}
```

Checker verifica se um slug já está em uso em um repositório ou banco de dados.

**Métodos da interface:**

- `Exists` (`func(ctx context.Context, slug string) (bool, error)`)

#### `type CheckerFunc` (named)

```go
type CheckerFunc func(ctx context.Context, slug string) (bool, error)
```

CheckerFunc adapta uma função comum para implementar a interface Checker.

**Métodos:**

```go
func (f CheckerFunc) Exists(ctx context.Context, slug string) (bool, error)
```

- **Parâmetros:** `ctx context.Context`, `slug string`
- **Retornos:** `bool`, `error`

Exists chama a função subjacente.

#### `type CollisionStrategy` (named)

```go
type CollisionStrategy int
```

CollisionStrategy define como resolver colisões em GenerateUnique.

#### `type Generator` (struct)

```go
type Generator struct {
	cfg config
}
```

Generator gera slugs configuráveis nos modos ModeText, ModeTextWithSuffix e ModeRandom.

**Construtores:**

```go
func NewGenerator(opts ...Option) *Generator
```

- **Parâmetros:** `opts ...Option`
- **Retornos:** `*Generator`

NewGenerator cria um novo Generator com as opções fornecidas.

**Métodos:**

```go
func (g *Generator) Generate(input string) (string, error)
```

- **Parâmetros:** `input string`
- **Retornos:** `string`, `error`

Generate gera um slug de acordo com o Mode configurado.

```go
func (g *Generator) GenerateUnique(ctx context.Context, input string, checker Checker) (string, error)
```

- **Parâmetros:** `ctx context.Context`, `input string`, `checker Checker`
- **Retornos:** `string`, `error`

GenerateUnique gera um slug único consultando o Checker informado.
Em caso de colisão, aplica CollisionSequential (ex.: post-2, post-3) ou
CollisionRandomSuffix (ex.: post-k7x9) até MaxAttempts (padrão 20).

#### `type HistoryEntry` (struct)

```go
type HistoryEntry struct {
	TenantID    string
	EntityType  string
	EntityID    string
	OldSlug     string
	CurrentSlug string
	CreatedAt   time.Time
}
```

HistoryEntry registra uma mudança de slug para suporte a redirects HTTP 301.

**Campos:**

- `TenantID` (`string`)
- `EntityType` (`string`)
- `EntityID` (`string`)
- `OldSlug` (`string`)
- `CurrentSlug` (`string`)
- `CreatedAt` (`time.Time`)

#### `type HistoryStore` (interface)

```go
type HistoryStore interface {
	RecordChange(ctx context.Context, entry HistoryEntry) error
	ResolveCurrent(ctx context.Context, tenantID, entityType, slug string) (currentSlug string, redirected bool, err error)
	ListByEntity(ctx context.Context, tenantID, entityType, entityID string) ([]HistoryEntry, error)
}
```

HistoryStore armazena e resolve o histórico de slugs renomeados.

**Métodos da interface:**

- `RecordChange` (`func(ctx context.Context, entry HistoryEntry) error`)
- `ResolveCurrent` (`func(ctx context.Context, tenantID, entityType, slug string) (currentSlug string, redirected bool, err error)`)
- `ListByEntity` (`func(ctx context.Context, tenantID, entityType, entityID string) ([]HistoryEntry, error)`)

#### `type MemoryHistoryStore` (struct)

```go
type MemoryHistoryStore struct {
	mu        sync.RWMutex
	redirects map[historyKey]string
	byEntity  map[entityKey][]HistoryEntry
}
```

MemoryHistoryStore é uma implementação thread-safe em memória de HistoryStore.

**Construtores:**

```go
func NewMemoryHistoryStore() *MemoryHistoryStore
```

- **Retornos:** `*MemoryHistoryStore`

NewMemoryHistoryStore cria uma nova instância de MemoryHistoryStore.

**Métodos:**

```go
func (s *MemoryHistoryStore) ListByEntity(ctx context.Context, tenantID, entityType, entityID string) ([]HistoryEntry, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `entityType string`, `entityID string`
- **Retornos:** `[]HistoryEntry`, `error`

ListByEntity retorna uma cópia do histórico de mudanças de uma entidade.

```go
func (s *MemoryHistoryStore) RecordChange(ctx context.Context, entry HistoryEntry) error
```

- **Parâmetros:** `ctx context.Context`, `entry HistoryEntry`
- **Retornos:** `error`

RecordChange registra a alteração de OldSlug para CurrentSlug.

```go
func (s *MemoryHistoryStore) ResolveCurrent(ctx context.Context, tenantID, entityType, slug string) (string, bool, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `entityType string`, `slug string`
- **Retornos:** `string`, `bool`, `error`

ResolveCurrent resolve um slug possivelmente antigo para o slug atual,
acompanhando cadeias de renomeações (ex.: A -> B -> C resolve A -> C).

#### `type Mode` (named)

```go
type Mode int
```

Mode define o modo de geração de slugs do Generator.

#### `type Option` (named)

```go
type Option func(*config)
```

Option configura o comportamento de Slugify, Validate e Generator.

**Construtores:**

```go
func WithAlphabet(alphabet string) Option
```

- **Parâmetros:** `alphabet string`
- **Retornos:** `Option`

WithAlphabet define o alfabeto usado na geração de códigos aleatórios.

```go
func WithCollisionStrategy(s CollisionStrategy) Option
```

- **Parâmetros:** `s CollisionStrategy`
- **Retornos:** `Option`

WithCollisionStrategy define a estratégia de resolução de colisões em GenerateUnique.

```go
func WithLowercase(v bool) Option
```

- **Parâmetros:** `v bool`
- **Retornos:** `Option`

WithLowercase controla se o slug é convertido para letras minúsculas.

```go
func WithMaxAttempts(n int) Option
```

- **Parâmetros:** `n int`
- **Retornos:** `Option`

WithMaxAttempts define o número máximo de tentativas em GenerateUnique.

```go
func WithMaxLength(n int) Option
```

- **Parâmetros:** `n int`
- **Retornos:** `Option`

WithMaxLength define o comprimento máximo do slug (0 desativa o limite).

```go
func WithMinLength(n int) Option
```

- **Parâmetros:** `n int`
- **Retornos:** `Option`

WithMinLength define o comprimento mínimo aceito na validação.

```go
func WithMode(mode Mode) Option
```

- **Parâmetros:** `mode Mode`
- **Retornos:** `Option`

WithMode define o modo de geração do Generator.

```go
func WithPrefix(prefix string) Option
```

- **Parâmetros:** `prefix string`
- **Retornos:** `Option`

WithPrefix define um prefixo opcional para ModeRandom e ModeTextWithSuffix
(ex.: "usr_" produz "usr_k7x9m2p4").

```go
func WithRandomLength(n int) Option
```

- **Parâmetros:** `n int`
- **Retornos:** `Option`

WithRandomLength define o tamanho do código aleatório usado em ModeRandom.

```go
func WithReserved(words ...string) Option
```

- **Parâmetros:** `words ...string`
- **Retornos:** `Option`

WithReserved adiciona palavras reservadas extras à lista atual.

```go
func WithSeparator(sep rune) Option
```

- **Parâmetros:** `sep rune`
- **Retornos:** `Option`

WithSeparator define o separador de palavras ('-' ou '_').
Valores diferentes de '-' e '_' são ignorados.

```go
func WithSuffixLength(n int) Option
```

- **Parâmetros:** `n int`
- **Retornos:** `Option`

WithSuffixLength define o tamanho do sufixo aleatório usado em
ModeTextWithSuffix e CollisionRandomSuffix.

```go
func WithoutDefaultReserved() Option
```

- **Retornos:** `Option`

WithoutDefaultReserved remove a lista padrão de palavras reservadas.

#### `type PlaceholderStyle` (named)

```go
type PlaceholderStyle int
```

PlaceholderStyle define o formato dos placeholders SQL em SQLChecker.

#### `type SQLChecker` (struct)

```go
type SQLChecker struct {
	db          *sql.DB
	table       string
	column      string
	tenantCol   string
	tenantID    string
	hasTenant   bool
	idCol       string
	excludeID   any
	hasExclude  bool
	placeholder PlaceholderStyle
}
```

SQLChecker verifica unicidade de slugs diretamente em um *sql.DB,
validando estritamente todos os identificadores SQL contra SQL injection.

**Construtores:**

```go
func NewSQLChecker(db *sql.DB, table, column string, opts ...SQLOption) (*SQLChecker, error)
```

- **Parâmetros:** `db *sql.DB`, `table string`, `column string`, `opts ...SQLOption`
- **Retornos:** `*SQLChecker`, `error`

NewSQLChecker cria um SQLChecker validando tabela, coluna e opções SQL.

**Métodos:**

```go
func (c *SQLChecker) BuildQuery(slug string) (string, []any)
```

- **Parâmetros:** `slug string`
- **Retornos:** `string`, `[]any`

BuildQuery monta a consulta SQL parametrizada e a lista de argumentos.

```go
func (c *SQLChecker) Exists(ctx context.Context, slug string) (bool, error)
```

- **Parâmetros:** `ctx context.Context`, `slug string`
- **Retornos:** `bool`, `error`

Exists retorna true se o slug já existir na tabela configurada.

#### `type SQLOption` (named)

```go
type SQLOption func(*SQLChecker) error
```

SQLOption configura o SQLChecker.

**Construtores:**

```go
func WithExcludeID(idCol string, id any) SQLOption
```

- **Parâmetros:** `idCol string`, `id any`
- **Retornos:** `SQLOption`

WithExcludeID ignora o registro com o ID informado (útil ao atualizar um registro).

```go
func WithPlaceholderStyle(style PlaceholderStyle) SQLOption
```

- **Parâmetros:** `style PlaceholderStyle`
- **Retornos:** `SQLOption`

WithPlaceholderStyle define o estilo de placeholder SQL (? ou $1).

```go
func WithTenantFilter(tenantCol, tenantID string) SQLOption
```

- **Parâmetros:** `tenantCol string`, `tenantID string`
- **Retornos:** `SQLOption`

WithTenantFilter adiciona filtro por coluna de tenant à consulta de unicidade.

