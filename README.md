<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="brand/logo/logo-dark.svg" />
    <source media="(prefers-color-scheme: light)" srcset="brand/logo/logo-light.svg" />
    <img src="brand/logo/logo-light.svg" alt="Promovaweb Go SDK" width="280" />
  </picture>
</p>

<h1 align="center">Promovaweb Go SDK</h1>

<p align="center">
  <img src="brand/mascot/gopher-promovaweb.png" alt="Mascote Go Gopher com óculos da Promovaweb" width="96" />
</p>

Monorepo multi-módulo em Go da [Promovaweb](https://github.com/promovaweb), projetado com isolamento estrito de dependências por pacote (`go.mod` independente em cada subdiretório).

## Filosofia e isolamento por módulo

Cada pacote neste repositório possui seu próprio `go.mod` e versionamento sincronizado (`<módulo>/vX.Y.Z`). Isso garante que um serviço ou CLI possa importar apenas o módulo desejado sem puxar dependências transitivas de outros componentes do SDK.

## Estrutura de módulos

| Módulo | Import path | Dependências externas | Descrição |
| --- | --- | --- | --- |
| `identity` | `github.com/promovaweb/go-sdk/identity` | Nenhuma (stdlib pura) | Modelo imutável de ator/identidade e helpers de `context.Context`. |
| `tenant` | `github.com/promovaweb/go-sdk/tenant` | Nenhuma (stdlib pura) | Contexto multi-tenant *fail-closed*, validação de ID e middleware `net/http`. |
| `vault` | `github.com/promovaweb/go-sdk/vault` | Mínimas (`toml`, `x/crypto`) | Cofre cifrado de credenciais (AES-256-GCM), rotação de chave e `settings.toml`. |
| `mcp` | `github.com/promovaweb/go-sdk/mcp` | `modelcontextprotocol/go-sdk`, `jwt`, `x/crypto` | Servidor MCP stdio/HTTP, OAuth 2.1, permissões, confirmação, Resources, Prompts, Completion, `Catalog()` e `CallTool` in-process. |
| `mcp/store/sqlite` | `github.com/promovaweb/go-sdk/mcp/store/sqlite` | `modernc.org/sqlite` | Persistência SQLite para OAuth e confirmações do `mcp`. |
| `cli` | `github.com/promovaweb/go-sdk/cli` | `spf13/cobra`, `x/term` | Motor CLI com OpenCLI, `--json`, `--skill`, completion e exit codes tipados. |
| `tui` | `github.com/promovaweb/go-sdk/tui` | `charm.land/*` v2 | Motor visual Bubble Tea v2 com shell, componentes, overlays, tema modern unix e harness por frame. |
| `server` | `github.com/promovaweb/go-sdk/server` | `go-sdk/mcp` | Servidor HTTP com `/api/v1`, OpenAPI, SPA embutido via `fs.FS` e montagem direta de `go-sdk/mcp`. |

## Requisitos

- Go `1.27` ou superior
- Node.js (apenas para scripts auxiliares de release)

## Uso básico

Instale somente os módulos necessários no seu projeto:

```bash
go get github.com/promovaweb/go-sdk/identity
go get github.com/promovaweb/go-sdk/tenant
go get github.com/promovaweb/go-sdk/vault
```

Exemplo com `identity` e `tenant`:

```go
package main

import (
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/identity"
	"github.com/promovaweb/go-sdk/tenant"
)

func main() {
	ctx, err := tenant.WithTenant(context.Background(), "acme-prod")
	if err != nil {
		panic(err)
	}

	ctx = identity.WithActor(ctx, identity.Actor{
		ID:       "usr_123",
		Type:     identity.TypeUser,
		TenantID: "acme-prod",
		Roles:    []string{"admin"},
	})

	tenantID, _ := tenant.Require(ctx)
	actor := identity.MustFromContext(ctx)
	fmt.Printf("tenant=%s actor=%s admin=%v\n", tenantID, actor.ID, actor.HasRole("admin"))
}
```

## Desenvolvimento local

Este repositório usa `go.work` para facilitar o desenvolvimento conjunto de todos os módulos:

```bash
make modules   # Lista todos os módulos (go.mod) do monorepo
make test      # Executa go test -race ./... em cada módulo
make vet       # Executa go vet ./... em cada módulo
make fmt       # Executa gofmt em todos os arquivos Go
```

Consulte [CONTRIBUTING.md](CONTRIBUTING.md) para detalhes de contribuição e convenções.

## Licença

Distribuído sob a licença [MIT](LICENSE). Copyright (c) 2027 Promovaweb.
