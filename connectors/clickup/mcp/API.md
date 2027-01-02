# Referência Completa de API — `github.com/promovaweb/go-sdk/connectors/clickup/mcp`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 1 tipo(s), 4 função(ões), 0 método(s), 0 constante(s), 0 variável(is)

## Pacote `clickupmcp`

```go
import "github.com/promovaweb/go-sdk/connectors/clickup/mcp"
```

Package clickupmcp exposes an isolated Model Context Protocol (MCP) server
for the ClickUp Public API built on github.com/promovaweb/go-sdk/runtime/mcp
and github.com/promovaweb/go-sdk/connectors/clickup.

By default the server operates in fail-closed read-only mode. Write tools
are registered and permitted only when [WithEnableWriteTools](true) is
explicitly passed.

### Funções

```go
func Module(client *clickup.Client, opts ...Option) (sdkmcp.Module, error)
```

- **Parâmetros:** `client *clickup.Client`, `opts ...Option`
- **Retornos:** `sdkmcp.Module`, `error`

Module builds an [sdkmcp.Module] containing the ClickUp MCP tools.
Read-only tools are always included; write tools are included only when
[WithEnableWriteTools](true) is provided.

```go
func NewServer(client *clickup.Client, opts ...Option) (*sdkmcp.Server, error)
```

- **Parâmetros:** `client *clickup.Client`, `opts ...Option`
- **Retornos:** `*sdkmcp.Server`, `error`

NewServer constructs a ready-to-run [*sdkmcp.Server] exposing the ClickUp
MCP tools with the "clickup_" prefix. Write tools are disabled by default
and are only registered and allowed when [WithEnableWriteTools](true) is
passed.

```go
func RegisterTools(srv *sdkmcp.Server, client *clickup.Client, opts ...Option) error
```

- **Parâmetros:** `srv *sdkmcp.Server`, `client *clickup.Client`, `opts ...Option`
- **Retornos:** `error`

RegisterTools validates srv and client and prepares the ClickUp toolset
according to opts. Because [sdkmcp.Server] registers tools declaratively
through [sdkmcp.WithModule] during [sdkmcp.New], callers composing a
multi-module server should pass [Module] to [sdkmcp.WithModule], or use
[NewServer] for a standalone ClickUp MCP server.

### Tipos

#### `type Option` (named)

```go
type Option func(*config)
```

Option customizes the ClickUp MCP server and tool registration.

**Construtores:**

```go
func WithEnableWriteTools(enabled bool) Option
```

- **Parâmetros:** `enabled bool`
- **Retornos:** `Option`

WithEnableWriteTools enables or disables ClickUp write/mutation tools.
By default, write tools are disabled (fail-closed read-only mode).

