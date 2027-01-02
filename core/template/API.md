# Referência Completa de API — `github.com/promovaweb/go-sdk/core/template`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 4 tipo(s), 8 função(ões), 4 método(s), 2 constante(s), 6 variável(is)

## Pacote `tmpl`

```go
import "github.com/promovaweb/go-sdk/core/template"
```

Package tmpl implements a pure-stdlib, logic-less Mustache-style template
engine with dot-notation resolution, sections, loops, inverted sections,
partials with cycle/depth protection, pipe filters, variable extraction,
strict missing-variable validation, automatic HTML escaping (anti-XSS), and
output size limits (anti template bomb).

Zero external dependencies and zero CGO.

### Constantes

- `DefaultMaxDepth` = `16`: DefaultMaxDepth is the default maximum partial nesting depth.
- `DefaultMaxOutputBytes` = `1 << 20`: DefaultMaxOutputBytes is the default maximum rendered output size (1 MiB).

### Variáveis e Erros

- `ErrMaxDepthExceeded`: Sentinel errors returned by Engine operations.
- `ErrMaxOutputExceeded`: Sentinel errors returned by Engine operations.
- `ErrMissingVariable`: Sentinel errors returned by Engine operations.
- `ErrPartialNotFound`: Sentinel errors returned by Engine operations.
- `ErrSyntax`: Sentinel errors returned by Engine operations.
- `ErrUnknownFilter`: Sentinel errors returned by Engine operations.

### Funções

```go
func ExtractVariables(src string) []string
```

- **Parâmetros:** `src string`
- **Retornos:** `[]string`

ExtractVariables parses src and returns a sorted, deduplicated slice of all
variable paths referenced in the template (excluding comments, partials,
and the implicit "." current-item marker).

```go
func ValidateVars(src string, data any) error
```

- **Parâmetros:** `src string`, `data any`
- **Retornos:** `error`

ValidateVars verifies that every variable extracted from src exists in data.
It returns ErrMissingVariable wrapping the first missing variable name.

### Tipos

#### `type Engine` (struct)

```go
type Engine struct {
	mu             sync.RWMutex
	filters        map[string]FilterFunc
	strictMissing  bool
	maxDepth       int
	maxOutputBytes int
	partialLoader  PartialLoader
}
```

Engine renders Mustache-style templates safely with optional HTML escaping,
filters, partials, depth limits, and output size limits.
It is safe for concurrent use by multiple goroutines.

**Construtores:**

```go
func New(opts ...Option) *Engine
```

- **Parâmetros:** `opts ...Option`
- **Retornos:** `*Engine`

New creates a new Engine with the provided options and built-in filters.

**Métodos:**

```go
func (e *Engine) RegisterFilter(name string, fn FilterFunc)
```

- **Parâmetros:** `name string`, `fn FilterFunc`

RegisterFilter registers or overrides a named filter on the Engine.

```go
func (e *Engine) RenderHTML(src string, data any) (string, error)
```

- **Parâmetros:** `src string`, `data any`
- **Retornos:** `string`, `error`

RenderHTML renders src with data, automatically HTML-escaping `{{var}}`.
Raw output is emitted only for `{{{var}}}` and `{{&var}}`.

```go
func (e *Engine) RenderText(src string, data any) (string, error)
```

- **Parâmetros:** `src string`, `data any`
- **Retornos:** `string`, `error`

RenderText renders src with data in plain text mode (no HTML escaping).

```go
func (e *Engine) ValidateVars(src string, data any) error
```

- **Parâmetros:** `src string`, `data any`
- **Retornos:** `error`

ValidateVars delegates to the package-level ValidateVars function.

#### `type FilterFunc` (named)

```go
type FilterFunc func(val any, arg string) (any, error)
```

FilterFunc transforms a value using an optional string argument (from `:arg`).

#### `type Option` (named)

```go
type Option func(*Engine)
```

Option configures an Engine.

**Construtores:**

```go
func WithMaxDepth(depth int) Option
```

- **Parâmetros:** `depth int`
- **Retornos:** `Option`

WithMaxDepth sets the maximum allowed nesting depth for partials.

```go
func WithMaxOutputBytes(limit int) Option
```

- **Parâmetros:** `limit int`
- **Retornos:** `Option`

WithMaxOutputBytes sets the maximum allowed rendered output size in bytes.

```go
func WithPartials(loader PartialLoader) Option
```

- **Parâmetros:** `loader PartialLoader`
- **Retornos:** `Option`

WithPartials configures a custom PartialLoader.

```go
func WithPartialsFS(fsys fs.FS) Option
```

- **Parâmetros:** `fsys fs.FS`
- **Retornos:** `Option`

WithPartialsFS configures partial loading from an fs.FS.
It tries the exact name first, then name+".mustache", then name+".html",
then name+".txt".

```go
func WithStrictMissing(strict bool) Option
```

- **Parâmetros:** `strict bool`
- **Retornos:** `Option`

WithStrictMissing enables failing with ErrMissingVariable when a referenced
variable does not exist in the rendering context.

#### `type PartialLoader` (named)

```go
type PartialLoader func(name string) (string, error)
```

PartialLoader resolves a partial template source by name.

