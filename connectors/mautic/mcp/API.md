# Referência Completa de API — `github.com/promovaweb/go-sdk/connectors/mautic/mcp`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 1 tipo(s), 4 função(ões), 0 método(s), 0 constante(s), 0 variável(is)

## Pacote `mauticmcp`

```go
import "github.com/promovaweb/go-sdk/connectors/mautic/mcp"
```

Package mauticmcp provides an isolated Model Context Protocol (MCP) server
for Mautic REST API v1 built on top of github.com/promovaweb/go-sdk/runtime/mcp
and github.com/promovaweb/go-sdk/connectors/mautic.

By default, the server operates in a fail-closed read-only profile: only
read-only tools are registered and exposed. Write mutations are opt-in via
[WithEnableWriteTools].

### Funções

```go
func Module(client *mautic.Client, opts ...Option) sdkmcp.Module
```

- **Parâmetros:** `client *mautic.Client`, `opts ...Option`
- **Retornos:** `sdkmcp.Module`

Module builds an sdkmcp.Module exposing the Mautic MCP tools.
Read-only tools are always included; write tools are included only when
WithEnableWriteTools(true) is passed.

```go
func NewServer(client *mautic.Client, opts ...Option) (*sdkmcp.Server, error)
```

- **Parâmetros:** `client *mautic.Client`, `opts ...Option`
- **Retornos:** `*sdkmcp.Server`, `error`

NewServer constructs a ready-to-run *sdkmcp.Server exposing the Mautic MCP
tools. Write tools are disabled by default unless WithEnableWriteTools(true)
is provided.

```go
func RegisterTools(srv *sdkmcp.Server, client *mautic.Client, opts ...Option) error
```

- **Parâmetros:** `srv *sdkmcp.Server`, `client *mautic.Client`, `opts ...Option`
- **Retornos:** `error`

RegisterTools registers the Mautic MCP tools directly on an existing
*sdkmcp.Server's underlying MCP server. Write tools are registered only when
WithEnableWriteTools(true) is provided.

### Tipos

#### `type Option` (named)

```go
type Option func(*config)
```

Option customizes the Mautic MCP module and server.

**Construtores:**

```go
func WithEnableWriteTools(enabled bool) Option
```

- **Parâmetros:** `enabled bool`
- **Retornos:** `Option`

WithEnableWriteTools controls whether write/mutation tools are registered
and enabled. By default, write tools are disabled (fail-closed read-only).

