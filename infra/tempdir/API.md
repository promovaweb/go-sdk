# Referência Completa de API — `github.com/promovaweb/go-sdk/infra/tempdir`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 9 tipo(s), 12 função(ões), 13 método(s), 0 constante(s), 4 variável(is)

## Pacote `tempdir`

```go
import "github.com/promovaweb/go-sdk/infra/tempdir"
```

Package tempdir fornece gestão automática de diretórios temporários em disco
com limpeza em quatro camadas:

 1. Determinística: Scope.Close() e Manager.WithScope() (incluindo captura de panic).
 2. Reativa: cancelamento automático quando o context.Context é cancelado (CloseOnCancel).
 3. Coletor de lixo: runtime.AddCleanup (Go 1.27) caso um Scope seja coletado sem Close().
 4. Pós-crash: Manager.Sweep() e Manager.StartReaper() removem diretórios expirados por TTL
    ou órfãos cujo PID de origem não está mais ativo.

O módulo utiliza apenas a biblioteca padrão do Go, sem dependências externas.

### Variáveis e Erros

- `ErrInvalidConfig`: ErrInvalidConfig indica configuração inválida fornecida ao Manager ou Scope.
- `ErrPathTraversal`: ErrPathTraversal indica uma tentativa de acessar caminho fora do diretório do escopo.
- `ErrQuotaExceeded`: ErrQuotaExceeded indica que uma operação ultrapassaria MaxScopeBytes ou MaxTotalBytes.
- `ErrScopeClosed`: ErrScopeClosed indica que o escopo já foi fechado e não aceita novas operações.

### Tipos

#### `type Config` (struct)

```go
type Config struct {
	Root          string
	DefaultTTL    time.Duration
	MaxTotalBytes int64
	MaxScopeBytes int64
	CloseOnCancel bool
	Clock         func() time.Time
	PIDChecker    func(int) bool
}
```

Config define os parâmetros de funcionamento do Manager.

**Campos:**

- `Root` (`string`)
- `DefaultTTL` (`time.Duration`)
- `MaxTotalBytes` (`int64`)
- `MaxScopeBytes` (`int64`)
- `CloseOnCancel` (`bool`)
- `Clock` (`func() time.Time`)
- `PIDChecker` (`func(int) bool`)

#### `type Manager` (struct)

```go
type Manager struct {
	cfg Config

	mu             sync.Mutex
	activeDirs     map[string]struct{} // id -> struct{} (não retém *Scope para não impedir GC)
	createdTotal   atomic.Int64
	closedTotal    atomic.Int64
	sweepsTotal    atomic.Int64
	sweptTotal     atomic.Int64
	reclaimedBytes atomic.Int64
}
```

Manager gerencia o ciclo de vida, cotas e limpeza de diretórios temporários.

**Construtores:**

```go
func NewManager(opts ...ManagerOption) (*Manager, error)
```

- **Parâmetros:** `opts ...ManagerOption`
- **Retornos:** `*Manager`, `error`

NewManager cria e valida um Manager com as opções fornecidas.

**Métodos:**

```go
func (m *Manager) ListScopes() ([]ScopeInfo, error)
```

- **Retornos:** `[]ScopeInfo`, `error`

ListScopes lista os escopos presentes no diretório raiz com seus metadados e tamanho atual.

```go
func (m *Manager) NewScope(ctx context.Context, opts ...ScopeOption) (*Scope, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ...ScopeOption`
- **Retornos:** `*Scope`, `error`

NewScope cria um novo diretório temporário isolado, grava os metadados .scope.json
e registra as camadas de limpeza (CloseOnCancel e runtime.AddCleanup).

```go
func (m *Manager) StartReaper(ctx context.Context, interval time.Duration) (stop func())
```

- **Parâmetros:** `ctx context.Context`, `interval time.Duration`
- **Retornos:** `stop func()`

StartReaper inicia uma goroutine em background que executa Sweep periodicamente
até que ctx seja cancelado ou a função stop retornada seja chamada.

```go
func (m *Manager) Stats() Stats
```

- **Retornos:** `Stats`

Stats retorna um snapshot das métricas acumuladas pelo Manager.

```go
func (m *Manager) Sweep(ctx context.Context) (SweepReport, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `SweepReport`, `error`

Sweep varre o diretório raiz e remove escopos cujo TTL expirou ou cujo PID
de origem não está mais ativo.

```go
func (m *Manager) WithScope(ctx context.Context, fn func(*Scope) error, opts ...ScopeOption) (retErr error)
```

- **Parâmetros:** `ctx context.Context`, `fn func(*Scope) error`, `opts ...ScopeOption`
- **Retornos:** `retErr error`

WithScope cria um escopo, executa fn e garante a limpeza do diretório ao final,
inclusive capturando eventuais panics e convertendo-os em erro.

#### `type ManagerOption` (named)

```go
type ManagerOption func(*Config)
```

ManagerOption configura uma instância de Manager.

**Construtores:**

```go
func WithClock(fn func() time.Time) ManagerOption
```

- **Parâmetros:** `fn func() time.Time`
- **Retornos:** `ManagerOption`

WithClock injeta uma função de relógio para testes determinísticos.

```go
func WithCloseOnCancel(enabled bool) ManagerOption
```

- **Parâmetros:** `enabled bool`
- **Retornos:** `ManagerOption`

WithCloseOnCancel define se escopos criados com um context cancelável devem ser
fechados automaticamente quando o context for cancelado.

```go
func WithDefaultTTL(d time.Duration) ManagerOption
```

- **Parâmetros:** `d time.Duration`
- **Retornos:** `ManagerOption`

WithDefaultTTL define o tempo de vida padrão de cada escopo.

```go
func WithMaxScopeBytes(n int64) ManagerOption
```

- **Parâmetros:** `n int64`
- **Retornos:** `ManagerOption`

WithMaxScopeBytes define o limite máximo de bytes por escopo individual.
Zero ou negativo desabilita o limite.

```go
func WithMaxTotalBytes(n int64) ManagerOption
```

- **Parâmetros:** `n int64`
- **Retornos:** `ManagerOption`

WithMaxTotalBytes define o limite máximo de bytes somados em todos os escopos do Manager.
Zero ou negativo desabilita o limite.

```go
func WithPIDChecker(fn func(int) bool) ManagerOption
```

- **Parâmetros:** `fn func(int) bool`
- **Retornos:** `ManagerOption`

WithPIDChecker injeta uma função para verificar se um PID ainda está ativo.

```go
func WithRoot(dir string) ManagerOption
```

- **Parâmetros:** `dir string`
- **Retornos:** `ManagerOption`

WithRoot define o diretório raiz onde os escopos temporários serão criados.

#### `type Scope` (struct)

```go
type Scope struct {
	ID        string
	Dir       string
	Label     string
	ExpiresAt time.Time

	mgr           *Manager
	maxScopeBytes int64
	cleanup       runtime.Cleanup
	doneCh        chan struct{}

	mu     sync.RWMutex
	closed bool
}
```

Scope representa um diretório temporário isolado gerenciado por um Manager.

**Campos:**

- `ID` (`string`)
- `Dir` (`string`)
- `Label` (`string`)
- `ExpiresAt` (`time.Time`)

**Métodos:**

```go
func (s *Scope) Close() error
```

- **Retornos:** `error`

Close remove o diretório do escopo do disco, cancela o cleanup de GC e libera
recursos associados. É seguro e idempotente para chamadas concorrentes ou repetidas.

```go
func (s *Scope) CreateFile(rel string) (*os.File, error)
```

- **Parâmetros:** `rel string`
- **Retornos:** `*os.File`, `error`

CreateFile cria ou trunca um arquivo relativo ao escopo, criando diretórios
intermediários se necessário.

```go
func (s *Scope) Files() ([]string, error)
```

- **Retornos:** `[]string`, `error`

Files retorna a lista ordenada de caminhos relativos dos arquivos no escopo
(excluindo o arquivo interno .scope.json).

```go
func (s *Scope) Mkdir(rel string) error
```

- **Parâmetros:** `rel string`
- **Retornos:** `error`

Mkdir cria um subdiretório relativo ao escopo (incluindo pais intermediários).

```go
func (s *Scope) Path(rel string) (string, error)
```

- **Parâmetros:** `rel string`
- **Retornos:** `string`, `error`

Path resolve um caminho relativo dentro do diretório do escopo,
bloqueando tentativas de path traversal (como "../escape" ou caminhos absolutos).

```go
func (s *Scope) SizeBytes() (int64, error)
```

- **Retornos:** `int64`, `error`

SizeBytes retorna o tamanho total em bytes dos arquivos do usuário no escopo
(excluindo o arquivo interno .scope.json).

```go
func (s *Scope) WriteFile(rel string, data []byte, perm fs.FileMode) error
```

- **Parâmetros:** `rel string`, `data []byte`, `perm fs.FileMode`
- **Retornos:** `error`

WriteFile grava dados em um arquivo relativo ao escopo, criando diretórios
intermediários se necessário e validando as cotas MaxScopeBytes e MaxTotalBytes.

#### `type ScopeConfig` (struct)

```go
type ScopeConfig struct {
	Label         string
	TTL           time.Duration
	MaxScopeBytes int64
	CloseOnCancel *bool
}
```

ScopeConfig define opções específicas para a criação de um Scope.

**Campos:**

- `Label` (`string`)
- `TTL` (`time.Duration`)
- `MaxScopeBytes` (`int64`)
- `CloseOnCancel` (`*bool`)

#### `type ScopeInfo` (struct)

```go
type ScopeInfo struct {
	ID        string    `json:"id"`
	Dir       string    `json:"dir"`
	Label     string    `json:"label"`
	PID       int       `json:"pid"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
	SizeBytes int64     `json:"size_bytes"`
}
```

ScopeInfo representa informações resumidas de um escopo existente em disco.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `Dir` (`string`) — tag ``json:"dir"``
- `Label` (`string`) — tag ``json:"label"``
- `PID` (`int`) — tag ``json:"pid"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``
- `ExpiresAt` (`time.Time`) — tag ``json:"expires_at"``
- `SizeBytes` (`int64`) — tag ``json:"size_bytes"``

#### `type ScopeOption` (named)

```go
type ScopeOption func(*ScopeConfig)
```

ScopeOption configura a criação de um Scope individual.

**Construtores:**

```go
func WithLabel(label string) ScopeOption
```

- **Parâmetros:** `label string`
- **Retornos:** `ScopeOption`

WithLabel define um rótulo descritivo para o escopo.

```go
func WithScopeCloseOnCancel(enabled bool) ScopeOption
```

- **Parâmetros:** `enabled bool`
- **Retornos:** `ScopeOption`

WithScopeCloseOnCancel sobrescreve CloseOnCancel para um escopo específico.

```go
func WithScopeMaxBytes(n int64) ScopeOption
```

- **Parâmetros:** `n int64`
- **Retornos:** `ScopeOption`

WithScopeMaxBytes sobrescreve MaxScopeBytes para um escopo específico.

```go
func WithTTL(d time.Duration) ScopeOption
```

- **Parâmetros:** `d time.Duration`
- **Retornos:** `ScopeOption`

WithTTL sobrescreve o DefaultTTL do Manager para um escopo específico.

#### `type Stats` (struct)

```go
type Stats struct {
	ActiveScopes   int
	CreatedTotal   int64
	ClosedTotal    int64
	SweepsTotal    int64
	SweptTotal     int64
	ReclaimedBytes int64
}
```

Stats apresenta métricas acumuladas do Manager.

**Campos:**

- `ActiveScopes` (`int`)
- `CreatedTotal` (`int64`)
- `ClosedTotal` (`int64`)
- `SweepsTotal` (`int64`)
- `SweptTotal` (`int64`)
- `ReclaimedBytes` (`int64`)

#### `type SweepReport` (struct)

```go
type SweepReport struct {
	Scanned        int
	Removed        int
	Expired        int
	Orphaned       int
	ReclaimedBytes int64
	Errors         []error
}
```

SweepReport resume o resultado de uma execução de Manager.Sweep.

**Campos:**

- `Scanned` (`int`)
- `Removed` (`int`)
- `Expired` (`int`)
- `Orphaned` (`int`)
- `ReclaimedBytes` (`int64`)
- `Errors` (`[]error`)

