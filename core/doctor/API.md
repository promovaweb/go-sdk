# Referência Completa de API — `github.com/promovaweb/go-sdk/core/doctor`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 11 tipo(s), 8 função(ões), 16 método(s), 0 constante(s), 0 variável(is)

## Pacote `doctor`

```go
import "github.com/promovaweb/go-sdk/core/doctor"
```

### Tipos

#### `type BinaryCheck` (struct)

```go
type BinaryCheck struct {
	CheckName string
	Binary    string
	Hint      string
	LookPath  func(file string) (string, error)
}
```

BinaryCheck verifica se um executável está disponível no PATH.

**Campos:**

- `CheckName` (`string`)
- `Binary` (`string`)
- `Hint` (`string`)
- `LookPath` (`func(file string) (string, error)`)

**Construtores:**

```go
func NewBinaryCheck(binary, hint string) *BinaryCheck
```

- **Parâmetros:** `binary string`, `hint string`
- **Retornos:** `*BinaryCheck`

NewBinaryCheck cria um BinaryCheck para o binário e dica de instalação informados.

**Métodos:**

```go
func (c *BinaryCheck) Name() string
```

- **Retornos:** `string`

Name retorna o nome do check.

```go
func (c *BinaryCheck) Run(_ context.Context) Result
```

- **Parâmetros:** `_ context.Context`
- **Retornos:** `Result`

Run verifica a disponibilidade do binário usando LookPath.

#### `type Check` (interface)

```go
type Check interface {
	Name() string
	Run(ctx context.Context) Result
}
```

Check define a interface implementada por qualquer verificação de diagnóstico.

**Métodos da interface:**

- `Name` (`func() string`)
- `Run` (`func(ctx context.Context) Result`)

**Construtores:**

```go
func NamedCheck(name string, fn CheckFunc) Check
```

- **Parâmetros:** `name string`, `fn CheckFunc`
- **Retornos:** `Check`

NamedCheck cria um Check com nome explícito a partir de uma função.

#### `type CheckFunc` (named)

```go
type CheckFunc func(ctx context.Context) Result
```

CheckFunc adapta uma função simples para a interface Check.

**Métodos:**

```go
func (f CheckFunc) Name() string
```

- **Retornos:** `string`

Name retorna o nome padrão vazio; use NamedCheck para associar um nome fixo.

```go
func (f CheckFunc) Run(ctx context.Context) Result
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `Result`

Run executa a função de verificação.

#### `type DirWritableCheck` (struct)

```go
type DirWritableCheck struct {
	CheckName string
	Dir       string
	Hint      string
}
```

DirWritableCheck verifica se um diretório existe e aceita criação de arquivos.

**Campos:**

- `CheckName` (`string`)
- `Dir` (`string`)
- `Hint` (`string`)

**Construtores:**

```go
func NewDirWritableCheck(name, dir string) *DirWritableCheck
```

- **Parâmetros:** `name string`, `dir string`
- **Retornos:** `*DirWritableCheck`

NewDirWritableCheck cria um DirWritableCheck para o diretório informado.

**Métodos:**

```go
func (c *DirWritableCheck) Name() string
```

- **Retornos:** `string`

Name retorna o nome do check.

```go
func (c *DirWritableCheck) Run(_ context.Context) Result
```

- **Parâmetros:** `_ context.Context`
- **Retornos:** `Result`

Run testa se o diretório existe e permite escrita criando e removendo um arquivo temporário.

#### `type EnvCheck` (struct)

```go
type EnvCheck struct {
	CheckName string
	Vars      []string
	Hint      string
	LookupEnv func(key string) (string, bool)
}
```

EnvCheck verifica se variáveis de ambiente obrigatórias estão definidas e não vazias,
sem jamais expor seus valores no relatório.

**Campos:**

- `CheckName` (`string`)
- `Vars` (`[]string`)
- `Hint` (`string`)
- `LookupEnv` (`func(key string) (string, bool)`)

**Construtores:**

```go
func NewEnvCheck(name string, vars ...string) *EnvCheck
```

- **Parâmetros:** `name string`, `vars ...string`
- **Retornos:** `*EnvCheck`

NewEnvCheck cria um EnvCheck para as variáveis informadas.

**Métodos:**

```go
func (c *EnvCheck) Name() string
```

- **Retornos:** `string`

Name retorna o nome do check.

```go
func (c *EnvCheck) Run(_ context.Context) Result
```

- **Parâmetros:** `_ context.Context`
- **Retornos:** `Result`

Run verifica todas as variáveis configuradas sem expor seus valores.

#### `type HTTPCheck` (struct)

```go
type HTTPCheck struct {
	CheckName      string
	URL            string
	Method         string
	ExpectedStatus int
	Hint           string
	Client         *http.Client
}
```

HTTPCheck verifica a disponibilidade de um endpoint HTTP.

**Campos:**

- `CheckName` (`string`)
- `URL` (`string`)
- `Method` (`string`)
- `ExpectedStatus` (`int`)
- `Hint` (`string`)
- `Client` (`*http.Client`)

**Construtores:**

```go
func NewHTTPCheck(name, url string) *HTTPCheck
```

- **Parâmetros:** `name string`, `url string`
- **Retornos:** `*HTTPCheck`

NewHTTPCheck cria um HTTPCheck para a URL informada.

**Métodos:**

```go
func (c *HTTPCheck) Name() string
```

- **Retornos:** `string`

Name retorna o nome do check.

```go
func (c *HTTPCheck) Run(ctx context.Context) Result
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `Result`

Run executa a requisição HTTP respeitando o contexto recebido.

#### `type Report` (struct)

```go
type Report struct {
	Status    Status        `json:"status"`
	Results   []Result      `json:"results"`
	Passed    int           `json:"passed"`
	Warnings  int           `json:"warnings"`
	Failed    int           `json:"failed"`
	Duration  time.Duration `json:"duration"`
	Timestamp time.Time     `json:"timestamp"`
}
```

Report consolida todos os resultados executados pelo Runner.

**Campos:**

- `Status` (`Status`) — tag ``json:"status"``
- `Results` (`[]Result`) — tag ``json:"results"``
- `Passed` (`int`) — tag ``json:"passed"``
- `Warnings` (`int`) — tag ``json:"warnings"``
- `Failed` (`int`) — tag ``json:"failed"``
- `Duration` (`time.Duration`) — tag ``json:"duration"``
- `Timestamp` (`time.Time`) — tag ``json:"timestamp"``

**Métodos:**

```go
func (r Report) ExitCode() int
```

- **Retornos:** `int`

ExitCode retorna 0 quando não há falhas e 1 quando há pelo menos uma falha.

```go
func (r Report) JSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

JSON serializa o relatório em JSON formatado.

```go
func (r Report) OK() bool
```

- **Retornos:** `bool`

OK retorna true quando nenhuma verificação falhou (StatusFail == 0).

```go
func (r Report) Text() string
```

- **Retornos:** `string`

Text formata o relatório em texto limpo para exibição em terminal.

#### `type Result` (struct)

```go
type Result struct {
	Name     string            `json:"name"`
	Status   Status            `json:"status"`
	Message  string            `json:"message,omitempty"`
	Hint     string            `json:"hint,omitempty"`
	Duration time.Duration     `json:"duration"`
	Details  map[string]string `json:"details,omitempty"`
}
```

Result armazena o resultado de uma única verificação de diagnóstico.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``
- `Status` (`Status`) — tag ``json:"status"``
- `Message` (`string`) — tag ``json:"message,omitempty"``
- `Hint` (`string`) — tag ``json:"hint,omitempty"``
- `Duration` (`time.Duration`) — tag ``json:"duration"``
- `Details` (`map[string]string`) — tag ``json:"details,omitempty"``

#### `type Runner` (struct)

```go
type Runner struct {
	mu       sync.RWMutex
	checks   []Check
	parallel bool
	timeout  time.Duration
}
```

Runner gerencia e executa um conjunto de checks de diagnóstico.

**Construtores:**

```go
func NewRunner(opts ...RunnerOption) *Runner
```

- **Parâmetros:** `opts ...RunnerOption`
- **Retornos:** `*Runner`

NewRunner cria um novo Runner com as opções informadas.

**Métodos:**

```go
func (r *Runner) Register(checks ...Check) *Runner
```

- **Parâmetros:** `checks ...Check`
- **Retornos:** `*Runner`

Register adiciona um ou mais checks ao Runner, ignorando entradas nulas.

```go
func (r *Runner) Run(ctx context.Context) Report
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `Report`

Run executa todos os checks registrados e retorna um Report consolidado.

#### `type RunnerOption` (named)

```go
type RunnerOption func(*Runner)
```

RunnerOption configura o comportamento do Runner.

**Construtores:**

```go
func WithParallel(parallel bool) RunnerOption
```

- **Parâmetros:** `parallel bool`
- **Retornos:** `RunnerOption`

WithParallel define se os checks são executados em paralelo (padrão: true).

```go
func WithTimeout(d time.Duration) RunnerOption
```

- **Parâmetros:** `d time.Duration`
- **Retornos:** `RunnerOption`

WithTimeout define o timeout máximo por check individual (padrão: 10s).
Valores <= 0 desabilitam o timeout por check.

#### `type Status` (named)

```go
type Status string
```

Status representa o resultado de um check individual ou do relatório geral.

