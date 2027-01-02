# Referência Completa de API — `github.com/promovaweb/go-sdk/infra/pdf/renderer/chromium`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 8 tipo(s), 3 função(ões), 12 método(s), 1 constante(s), 0 variável(is)

## Pacote `chromium`

```go
import "github.com/promovaweb/go-sdk/infra/pdf/renderer/chromium"
```

Package chromium implements pdf.Renderer using local Linux server binaries
(Chromium, Google Chrome Headless, Playwright CLI, or Puppeteer CLI) with an
injectable CommandRunner, zero shell invocation (no sh -c), and full offline
testability.

### Constantes

- `DefaultTimeout` = `60 * time.Second`: DefaultTimeout is applied when Config.Timeout is zero or negative.

### Tipos

#### `type CommandRunner` (interface)

```go
type CommandRunner interface {
	LookPath(file string) (string, error)
	Run(ctx context.Context, binary string, args []string) (stdout []byte, stderr []byte, err error)
}
```

CommandRunner abstracts binary discovery and process execution so the renderer
can be tested 100% offline without spawning real browsers.

**Métodos da interface:**

- `LookPath` (`func(file string) (string, error)`)
- `Run` (`func(ctx context.Context, binary string, args []string) (stdout []byte, stderr []byte, err error)`)

#### `type Config` (struct)

```go
type Config struct {
	Engine    Engine
	Binary    string
	NoSandbox bool
	Timeout   time.Duration
	Runner    CommandRunner
	ExtraArgs []string
}
```

Config configures a local Chromium, Playwright, or Puppeteer Renderer.

**Campos:**

- `Engine` (`Engine`)
- `Binary` (`string`)
- `NoSandbox` (`bool`)
- `Timeout` (`time.Duration`)
- `Runner` (`CommandRunner`)
- `ExtraArgs` (`[]string`)

#### `type DependencyStatus` (struct)

```go
type DependencyStatus struct {
	Engine       Engine
	Binary       string
	Found        bool
	ResolvedPath string
	InstallHints map[string]string
}
```

DependencyStatus describes the availability of a rendering engine binary on the host.

**Campos:**

- `Engine` (`Engine`)
- `Binary` (`string`)
- `Found` (`bool`)
- `ResolvedPath` (`string`)
- `InstallHints` (`map[string]string`)

**Construtores:**

```go
func CheckDependencies(runner CommandRunner) []DependencyStatus
```

- **Parâmetros:** `runner CommandRunner`
- **Retornos:** `[]DependencyStatus`

CheckDependencies inspects the availability of Chromium, Playwright, and
Puppeteer binaries using runner (defaults to ExecRunner when nil) and returns
installation hints for apt, apk, brew, and npx.

#### `type Engine` (named)

```go
type Engine string
```

Engine identifies the headless browser CLI engine used for rendering.

#### `type ExecRunner` (struct)

```go
type ExecRunner struct{}
```

ExecRunner executes binaries directly via os/exec without invoking a shell (no sh -c).

**Métodos:**

```go
func (ExecRunner) LookPath(file string) (string, error)
```

- **Parâmetros:** `file string`
- **Retornos:** `string`, `error`

LookPath resolves a binary name using exec.LookPath.

```go
func (ExecRunner) Run(ctx context.Context, binary string, args []string) ([]byte, []byte, error)
```

- **Parâmetros:** `ctx context.Context`, `binary string`, `args []string`
- **Retornos:** `[]byte`, `[]byte`, `error`

Run executes binary with args directly via exec.CommandContext.

#### `type FakeCall` (struct)

```go
type FakeCall struct {
	Binary string
	Args   []string
}
```

FakeCall records a single Run invocation made against FakeRunner.

**Campos:**

- `Binary` (`string`)
- `Args` (`[]string`)

#### `type FakeRunner` (struct)

```go
type FakeRunner struct {
	mu      sync.Mutex
	paths   map[string]string
	runFunc func(ctx context.Context, binary string, args []string) ([]byte, []byte, error)
	calls   []FakeCall
}
```

FakeRunner is a thread-safe CommandRunner for deterministic offline tests.

**Construtores:**

```go
func NewFakeRunner() *FakeRunner
```

- **Retornos:** `*FakeRunner`

NewFakeRunner creates a FakeRunner with an initialized path registry.

**Métodos:**

```go
func (f *FakeRunner) Calls() []FakeCall
```

- **Retornos:** `[]FakeCall`

Calls returns a snapshot copy of all recorded Run calls.

```go
func (f *FakeRunner) LookPath(file string) (string, error)
```

- **Parâmetros:** `file string`
- **Retornos:** `string`, `error`

LookPath returns the registered path for file or an exec.ErrNotFound error.

```go
func (f *FakeRunner) Reset()
```

Reset clears all recorded calls.

```go
func (f *FakeRunner) Run(ctx context.Context, binary string, args []string) ([]byte, []byte, error)
```

- **Parâmetros:** `ctx context.Context`, `binary string`, `args []string`
- **Retornos:** `[]byte`, `[]byte`, `error`

Run records the invocation and delegates to the configured RunFunc.

```go
func (f *FakeRunner) SetPath(name, resolvedPath string)
```

- **Parâmetros:** `name string`, `resolvedPath string`

SetPath registers a binary name as available at resolvedPath.

```go
func (f *FakeRunner) SetRunFunc(fn func(ctx context.Context, binary string, args []string) ([]byte, []byte, error))
```

- **Parâmetros:** `fn func(ctx context.Context, binary string, args []string) ([]byte, []byte, error)`

SetRunFunc configures the handler invoked on Run.

#### `type Renderer` (struct)

```go
type Renderer struct {
	engine    Engine
	binary    string
	noSandbox bool
	timeout   time.Duration
	runner    CommandRunner
	extraArgs []string
}
```

Renderer implements pdf.Renderer using local headless browser binaries.

**Construtores:**

```go
func New(cfg Config) (*Renderer, error)
```

- **Parâmetros:** `cfg Config`
- **Retornos:** `*Renderer`, `error`

New creates a Renderer after validating Config and resolving the target binary.

**Métodos:**

```go
func (r *Renderer) Binary() string
```

- **Retornos:** `string`

Binary returns the resolved binary path used by this Renderer.

```go
func (r *Renderer) Engine() Engine
```

- **Retornos:** `Engine`

Engine returns the configured Engine.

```go
func (r *Renderer) RenderPDF(ctx context.Context, input pdf.HTMLInput, opts pdf.PDFOptions) ([]byte, error)
```

- **Parâmetros:** `ctx context.Context`, `input pdf.HTMLInput`, `opts pdf.PDFOptions`
- **Retornos:** `[]byte`, `error`

RenderPDF renders input to PDF bytes using the configured headless engine.
When input.HTML is provided, it is written to a temporary directory that is
always cleaned up before returning.

```go
func (r *Renderer) RenderScreenshot(ctx context.Context, input pdf.HTMLInput, opts pdf.ScreenshotOptions) ([]byte, error)
```

- **Parâmetros:** `ctx context.Context`, `input pdf.HTMLInput`, `opts pdf.ScreenshotOptions`
- **Retornos:** `[]byte`, `error`

RenderScreenshot captures a screenshot of input using the configured headless engine.

