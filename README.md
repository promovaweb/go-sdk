<p align="center">
  <img src="brand/logo/gopher-promovaweb.png" alt="Promovaweb Go SDK" width="160" />
</p>

<h1 align="center">Promovaweb Go SDK</h1>

Monorepo multi-módulo em Go da [Promovaweb](https://github.com/promovaweb), projetado com isolamento estrito de dependências por pacote (`go.mod` independente em cada subdiretório).

## Filosofia e isolamento por módulo

Cada pacote neste repositório possui seu próprio `go.mod` e versionamento sincronizado (`<módulo>/vX.Y.Z`). Isso garante que um serviço ou CLI possa importar apenas o módulo desejado sem puxar dependências transitivas de outros componentes do SDK.

## Estrutura de módulos

| Módulo | Import path | Dependências externas | Descrição |
| --- | --- | --- | --- |
| `identity` | `github.com/promovaweb/go-sdk/identity` | Nenhuma (stdlib pura) | Modelo imutável de ator/identidade e helpers de `context.Context`. |
| `tenant` | `github.com/promovaweb/go-sdk/tenant` | Nenhuma (stdlib pura) | Contexto multi-tenant *fail-closed*, validação de ID e middleware `net/http`. |
| `vault` | `github.com/promovaweb/go-sdk/vault` | Mínimas (`toml`, `x/crypto`) | Cofre cifrado de credenciais (AES-256-GCM), rotação de chave e `settings.toml`. |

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
