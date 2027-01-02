# Referência Completa de API — `github.com/promovaweb/go-sdk/runtime/agentrun`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 9 tipo(s), 5 função(ões), 8 método(s), 1 constante(s), 4 variável(is)

## Pacote `agentrun`

```go
import "github.com/promovaweb/go-sdk/runtime/agentrun"
```

Package agentrun fornece um executor seguro de processos e agentes CLI
com streaming linha a linha, controle de timeout, idle timeout, limite de
memória para saída, cancelamento via context e execução paralela limitada.

### Constantes

- `DefaultMaxOutputBytes` (`int64`) = `10 << 20`: DefaultMaxOutputBytes é o limite padrão (10 MiB) de bytes retidos em memória

### Variáveis e Erros

- `ErrCanceled`: ErrCanceled indica que a execução foi cancelada pelo contexto chamador.
- `ErrEmptyCommand`: ErrEmptyCommand indica que Spec.Command foi informado vazio.
- `ErrIdleTimeout`: ErrIdleTimeout indica que o processo ficou sem emitir saída além de Spec.IdleTimeout.
- `ErrTimeout`: ErrTimeout indica que a execução excedeu Spec.Timeout ou o deadline do contexto.

### Tipos

#### `type Backend` (interface)

```go
type Backend interface {
	Run(ctx context.Context, spec Spec) (Result, error)
}
```

Backend define o contrato injetável para executar um Spec.

**Métodos da interface:**

- `Run` (`func(ctx context.Context, spec Spec) (Result, error)`)

#### `type ExecBackend` (struct)

```go
type ExecBackend struct{}
```

ExecBackend executa processos reais via os/exec com streaming linha a linha,
controle de Timeout, IdleTimeout, cancelamento de contexto e limite de saída.

**Construtores:**

```go
func NewExecBackend() *ExecBackend
```

- **Retornos:** `*ExecBackend`

NewExecBackend cria uma instância padrão de ExecBackend.

**Métodos:**

```go
func (b *ExecBackend) Run(ctx context.Context, spec Spec) (Result, error)
```

- **Parâmetros:** `ctx context.Context`, `spec Spec`
- **Retornos:** `Result`, `error`

Run inicia e monitora o processo descrito por spec.

#### `type FakeBackend` (struct)

```go
type FakeBackend struct {
	mu             sync.Mutex
	handlers       map[string]FakeHandler
	defaultHandler FakeHandler
	calls          []Spec
}
```

FakeBackend é uma implementação thread-safe de Backend para testes 100% offline.

**Construtores:**

```go
func NewFakeBackend() *FakeBackend
```

- **Retornos:** `*FakeBackend`

NewFakeBackend cria um FakeBackend pronto para registrar respostas simuladas.

**Métodos:**

```go
func (f *FakeBackend) Calls() []Spec
```

- **Retornos:** `[]Spec`

Calls retorna uma cópia defensiva de todos os Specs recebidos até o momento.

```go
func (f *FakeBackend) Register(command string, resp FakeResponse)
```

- **Parâmetros:** `command string`, `resp FakeResponse`

Register associa uma FakeResponse fixa a um comando específico.

```go
func (f *FakeBackend) RegisterFunc(command string, fn FakeHandler)
```

- **Parâmetros:** `command string`, `fn FakeHandler`

RegisterFunc associa um handler dinâmico a um comando específico.

```go
func (f *FakeBackend) Run(ctx context.Context, spec Spec) (Result, error)
```

- **Parâmetros:** `ctx context.Context`, `spec Spec`
- **Retornos:** `Result`, `error`

Run simula a execução do Spec com suporte a streaming, Timeout, IdleTimeout,
cancelamento de contexto e truncamento por MaxOutputBytes.

```go
func (f *FakeBackend) SetDefault(fn FakeHandler)
```

- **Parâmetros:** `fn FakeHandler`

SetDefault define o handler usado quando nenhum comando específico corresponde.

#### `type FakeHandler` (named)

```go
type FakeHandler func(ctx context.Context, spec Spec) (FakeResponse, error)
```

FakeHandler gera dinamicamente uma FakeResponse a partir do Spec recebido.

#### `type FakeResponse` (struct)

```go
type FakeResponse struct {
	// ExitCode define o código de saída simulado.
	ExitCode int
	// StdoutLines lista as linhas emitidas em stdout.
	StdoutLines []string
	// StderrLines lista as linhas emitidas em stderr.
	StderrLines []string
	// StartDelay atrasa o início da emissão de linhas.
	StartDelay time.Duration
	// LineDelay atrasa a emissão entre cada linha.
	LineDelay time.Duration
	// Err força um erro imediato de execução (ex.: binário não encontrado).
	Err error
}
```

FakeResponse descreve o comportamento simulado pelo FakeBackend.

**Campos:**

- `ExitCode` (`int`): ExitCode define o código de saída simulado.
- `StdoutLines` (`[]string`): StdoutLines lista as linhas emitidas em stdout.
- `StderrLines` (`[]string`): StderrLines lista as linhas emitidas em stderr.
- `StartDelay` (`time.Duration`): StartDelay atrasa o início da emissão de linhas.
- `LineDelay` (`time.Duration`): LineDelay atrasa a emissão entre cada linha.
- `Err` (`error`): Err força um erro imediato de execução (ex.: binário não encontrado).

#### `type Result` (struct)

```go
type Result struct {
	// ExitCode é o código de saída do processo (-1 quando interrompido antes de concluir).
	ExitCode int
	// Stdout contém a saída padrão retida (limitada a MaxOutputBytes).
	Stdout string
	// Stderr contém a saída de erro retida (limitada a MaxOutputBytes).
	Stderr string
	// StdoutTruncated indica que stdout ultrapassou MaxOutputBytes e foi truncado.
	StdoutTruncated bool
	// StderrTruncated indica que stderr ultrapassou MaxOutputBytes e foi truncado.
	StderrTruncated bool
	// Duration é a duração total da execução.
	Duration time.Duration
	// TimedOut indica se a execução foi encerrada por timeout total.
	TimedOut bool
	// IdleTimedOut indica se a execução foi encerrada por inatividade.
	IdleTimedOut bool
	// Canceled indica se a execução foi cancelada pelo contexto.
	Canceled bool
	// StartedAt marca o instante de início da execução.
	StartedAt time.Time
	// FinishedAt marca o instante de término da execução.
	FinishedAt time.Time
}
```

Result consolida o resultado da execução de um processo.

**Campos:**

- `ExitCode` (`int`): ExitCode é o código de saída do processo (-1 quando interrompido antes de concluir).
- `Stdout` (`string`): Stdout contém a saída padrão retida (limitada a MaxOutputBytes).
- `Stderr` (`string`): Stderr contém a saída de erro retida (limitada a MaxOutputBytes).
- `StdoutTruncated` (`bool`): StdoutTruncated indica que stdout ultrapassou MaxOutputBytes e foi truncado.
- `StderrTruncated` (`bool`): StderrTruncated indica que stderr ultrapassou MaxOutputBytes e foi truncado.
- `Duration` (`time.Duration`): Duration é a duração total da execução.
- `TimedOut` (`bool`): TimedOut indica se a execução foi encerrada por timeout total.
- `IdleTimedOut` (`bool`): IdleTimedOut indica se a execução foi encerrada por inatividade.
- `Canceled` (`bool`): Canceled indica se a execução foi cancelada pelo contexto.
- `StartedAt` (`time.Time`): StartedAt marca o instante de início da execução.
- `FinishedAt` (`time.Time`): FinishedAt marca o instante de término da execução.

#### `type Runner` (struct)

```go
type Runner struct {
	backend        Backend
	maxConcurrency int
}
```

Runner coordena execuções sequenciais e paralelas sobre um Backend.

**Construtores:**

```go
func NewRunner(opts ...RunnerOption) *Runner
```

- **Parâmetros:** `opts ...RunnerOption`
- **Retornos:** `*Runner`

NewRunner cria um Runner com ExecBackend padrão e limite de concorrência seguro.

**Métodos:**

```go
func (r *Runner) Run(ctx context.Context, spec Spec) (Result, error)
```

- **Parâmetros:** `ctx context.Context`, `spec Spec`
- **Retornos:** `Result`, `error`

Run executa um único Spec utilizando o Backend configurado.

```go
func (r *Runner) RunParallel(ctx context.Context, specs []Spec) ([]Result, error)
```

- **Parâmetros:** `ctx context.Context`, `specs []Spec`
- **Retornos:** `[]Result`, `error`

RunParallel executa múltiplos Specs respeitando o limite MaxConcurrency do Runner.
Os resultados são retornados na mesma ordem dos Specs de entrada. Caso uma ou mais
execuções falhem com erro, eles são agregados via errors.Join.

#### `type RunnerOption` (named)

```go
type RunnerOption func(*Runner)
```

RunnerOption configura uma instância de Runner.

**Construtores:**

```go
func WithBackend(b Backend) RunnerOption
```

- **Parâmetros:** `b Backend`
- **Retornos:** `RunnerOption`

WithBackend injeta um Backend customizado (por exemplo, FakeBackend em testes).

```go
func WithMaxConcurrency(n int) RunnerOption
```

- **Parâmetros:** `n int`
- **Retornos:** `RunnerOption`

WithMaxConcurrency define o limite máximo de execuções simultâneas em RunParallel.

#### `type Spec` (struct)

```go
type Spec struct {
	// Command é o executável ou caminho do binário.
	Command string
	// Args são os argumentos passados ao comando.
	Args []string
	// Dir define o diretório de trabalho do processo.
	Dir string
	// Env contém variáveis extras no formato "CHAVE=VALOR" adicionadas ao ambiente.
	Env []string
	// Timeout limita a duração total da execução. Zero desabilita.
	Timeout time.Duration
	// IdleTimeout limita o tempo máximo sem novas linhas em stdout ou stderr. Zero desabilita.
	IdleTimeout time.Duration
	// OnStdout é chamado em tempo real para cada linha recebida em stdout.
	OnStdout func(line string)
	// OnStderr é chamado em tempo real para cada linha recebida em stderr.
	OnStderr func(line string)
	// MaxOutputBytes limita quantos bytes são retidos em Result.Stdout e Result.Stderr
	// (por fluxo). Se <= 0, usa DefaultMaxOutputBytes.
	MaxOutputBytes int64
}
```

Spec descreve um processo ou agente CLI a ser executado.

**Campos:**

- `Command` (`string`): Command é o executável ou caminho do binário.
- `Args` (`[]string`): Args são os argumentos passados ao comando.
- `Dir` (`string`): Dir define o diretório de trabalho do processo.
- `Env` (`[]string`): Env contém variáveis extras no formato "CHAVE=VALOR" adicionadas ao ambiente.
- `Timeout` (`time.Duration`): Timeout limita a duração total da execução. Zero desabilita.
- `IdleTimeout` (`time.Duration`): IdleTimeout limita o tempo máximo sem novas linhas em stdout ou stderr. Zero desabilita.
- `OnStdout` (`func(line string)`): OnStdout é chamado em tempo real para cada linha recebida em stdout.
- `OnStderr` (`func(line string)`): OnStderr é chamado em tempo real para cada linha recebida em stderr.
- `MaxOutputBytes` (`int64`): MaxOutputBytes limita quantos bytes são retidos em Result.Stdout e Result.Stderr

