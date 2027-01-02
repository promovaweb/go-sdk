# Referência Completa de API — `github.com/promovaweb/go-sdk/connectors/supabase/mcp`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 1 tipo(s), 4 função(ões), 0 método(s), 0 constante(s), 0 variável(is)

## Pacote `supabasemcp`

```go
import "github.com/promovaweb/go-sdk/connectors/supabase/mcp"
```

Package supabasemcp provides an isolated MCP server for the Supabase
Management API built on top of github.com/promovaweb/go-sdk/runtime/mcp.

Write and mutation tools are disabled by default (fail-closed) and must be
explicitly enabled with WithEnableWriteTools(true).

### Funções

```go
func Module(client *supabase.ManagementClient, opts ...Option) sdkmcp.Module
```

- **Parâmetros:** `client *supabase.ManagementClient`, `opts ...Option`
- **Retornos:** `sdkmcp.Module`

Module builds an sdkmcp.Module exposing the Supabase Management API MCP tools
backed by client. When WithEnableWriteTools(true) is not passed, only
read-only tools are included in the module.

```go
func NewServer(client *supabase.ManagementClient, opts ...Option) (*sdkmcp.Server, error)
```

- **Parâmetros:** `client *supabase.ManagementClient`, `opts ...Option`
- **Retornos:** `*sdkmcp.Server`, `error`

NewServer constructs a ready-to-use *sdkmcp.Server exposing the Supabase MCP
tools backed by client. Write tools are disabled by default (fail-closed)
unless WithEnableWriteTools(true) is supplied.

```go
func RegisterTools(srv *sdkmcp.Server, client *supabase.ManagementClient, opts ...Option) error
```

- **Parâmetros:** `srv *sdkmcp.Server`, `client *supabase.ManagementClient`, `opts ...Option`
- **Retornos:** `error`

RegisterTools registers the Supabase MCP tools on srv's underlying MCP server.
For full runtime/mcp catalog, permission, and CallTool support, prefer
NewServer or passing Module(client, opts...) to sdkmcp.New.

### Tipos

#### `type Option` (named)

```go
type Option func(*config)
```

Option customizes the Supabase MCP server and tool registration.

**Construtores:**

```go
func WithEnableWriteTools(enabled bool) Option
```

- **Parâmetros:** `enabled bool`
- **Retornos:** `Option`

WithEnableWriteTools enables or disables write/mutation MCP tools.
By default write tools are disabled (fail-closed).

