# Connector Asaas (`connectors/asaas` e `connectors/asaas/mcp`)

O connector Asaas integra a API v3 do Asaas em Go com zero dependências externas
no cliente HTTP e um servidor MCP pronto construído sobre `go-sdk/mcp`.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/connectors/asaas
go get github.com/promovaweb/go-sdk/connectors/asaas/mcp
```

## Cliente Go (`connectors/asaas`)

O pacote `asaas` usa apenas a biblioteca padrão do Go, com suporte nativo a
ambiente (`Production` e `Sandbox`), paginação automática (`Iter`), retry com
backoff, rate limit, upload e download de documentos, tipos monetários exatos
(`Money`, `Decimal`) e validação de webhooks (`WebhookHandler`).

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/promovaweb/go-sdk/connectors/asaas"
)

func main() {
	client, err := asaas.New(
		asaas.WithAPIKey("$aact_..."),
		asaas.WithEnvironment(asaas.Sandbox),
	)
	if err != nil {
		log.Fatal(err)
	}

	balance, err := client.Finance.GetBalance(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(balance.Balance)
}
```

Para testes 100% offline sem acessar a API real, use o pacote auxiliar
`github.com/promovaweb/go-sdk/connectors/asaas/asaastest`, que fornece um
servidor HTTP falso em memória com rotas da API v3 e gerador de eventos de
webhook.

## Servidor MCP (`connectors/asaas/mcp`)

O submódulo `connectors/asaas/mcp` expõe ferramentas MCP do Asaas usando
`github.com/promovaweb/go-sdk/runtime/mcp`, com perfil padrão somente leitura, suporte
multi-conta com ambiente explícito (`sandbox` ou `production`), confirmação
vinculada à prévia (`confirm_token`) e grupos isolados para operações que
movimentam dinheiro (`money_out`).

```go
package main

import (
	"context"
	"log"

	asaasmcp "github.com/promovaweb/go-sdk/connectors/asaas/mcp"
)

func main() {
	srv, err := asaasmcp.New(
		asaasmcp.WithAPIKey("$aact_..."),
		asaasmcp.WithEnvironment("sandbox"),
	)
	if err != nil {
		log.Fatal(err)
	}
	if err := srv.RunStdio(context.Background()); err != nil {
		log.Fatal(err)
	}
}
```

Exemplos prontos para STDIO e Streamable HTTP com OAuth 2.1 ficam em
`connectors/asaas/mcp/examples/stdio` e `connectors/asaas/mcp/examples/http`.

## Verificação

Execute sempre `go vet ./...` e `go test -race ./...` em `connectors/asaas` e
em `connectors/asaas/mcp`. Todos os testes rodam 100% offline sem chamadas à
API real e sem leitura de credenciais locais em `~/.asaasfy/`.
