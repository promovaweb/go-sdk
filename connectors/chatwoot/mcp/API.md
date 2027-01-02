# Referência Completa de API — `github.com/promovaweb/go-sdk/connectors/chatwoot/mcp`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 1 tipo(s), 4 função(ões), 0 método(s), 0 constante(s), 0 variável(is)

## Pacote `chatwootmcp`

```go
import "github.com/promovaweb/go-sdk/connectors/chatwoot/mcp"
```

Package chatwootmcp exposes a fail-closed Model Context Protocol (MCP)
server for the Chatwoot Application API built on top of
github.com/promovaweb/go-sdk/runtime/mcp and
github.com/promovaweb/go-sdk/connectors/chatwoot.

### Funções

```go
func Module(client *chatwoot.Client, opts ...Option) (sdkmcp.Module, error)
```

- **Parâmetros:** `client *chatwoot.Client`, `opts ...Option`
- **Retornos:** `sdkmcp.Module`, `error`

Module builds a ready-to-mount sdkmcp.Module for the given Chatwoot client.
By default, only read-only tools are included; pass WithEnableWriteTools(true)
to also include write tools.

```go
func NewServer(client *chatwoot.Client, opts ...Option) (*sdkmcp.Server, error)
```

- **Parâmetros:** `client *chatwoot.Client`, `opts ...Option`
- **Retornos:** `*sdkmcp.Server`, `error`

NewServer creates a ready-to-run *sdkmcp.Server exposing the Chatwoot MCP
tools. Write tools are disabled by default (fail-closed) and require
WithEnableWriteTools(true).

```go
func RegisterTools(srv *sdkmcp.Server, client *chatwoot.Client, opts ...Option) error
```

- **Parâmetros:** `srv *sdkmcp.Server`, `client *chatwoot.Client`, `opts ...Option`
- **Retornos:** `error`

RegisterTools registers Chatwoot MCP tools on an existing *sdkmcp.Server's
underlying MCP server. Prefer NewServer or Module with sdkmcp.WithModule when
constructing a new *sdkmcp.Server so that Server.Catalog() and
Server.CallTool() include all registered tools.

### Tipos

#### `type Option` (named)

```go
type Option func(*config)
```

Option customizes the Chatwoot MCP server and module.

**Construtores:**

```go
func WithEnableWriteTools(enable bool) Option
```

- **Parâmetros:** `enable bool`
- **Retornos:** `Option`

WithEnableWriteTools enables or disables Chatwoot write/mutation tools.
By default, write tools are disabled (fail-closed) and only read-only tools
are exposed.

