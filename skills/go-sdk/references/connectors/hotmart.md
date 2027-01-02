# Connector Hotmart (`connectors/hotmart` e `connectors/hotmart/mcp`)

O connector Hotmart é dividido em dois módulos independentes dentro do monorepo:

- `github.com/promovaweb/go-sdk/connectors/hotmart`: cliente HTTP em stdlib pura (zero dependências externas) cobrindo a API Hotmart (vendas, assinaturas, produtos, Club, cupons, links de pagamento, produtos físicos, ingressos, usuários e webhooks), com OAuth2 client credentials, retry/rate-limit, paginação e `hotmarttest` para testes offline.
- `github.com/promovaweb/go-sdk/connectors/hotmart/mcp`: servidor e módulo MCP construído sobre `github.com/promovaweb/go-sdk/runtime/mcp`, com perfil padrão somente leitura, grupos opcionais e operações financeiras isoladas sob confirmação obrigatória.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/connectors/hotmart
go get github.com/promovaweb/go-sdk/connectors/hotmart/mcp
```

## Uso do cliente (`connectors/hotmart`)

```go
package main

import (
	"context"
	"fmt"
	"log"

	hotmart "github.com/promovaweb/go-sdk/connectors/hotmart"
)

func main() {
	client, err := hotmart.NewFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	page, err := client.Sales.History(context.Background(), hotmart.SalesHistoryParams{})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("vendas retornadas: %d\n", len(page.Items))
}
```

### Variáveis de ambiente

- `HOTMART_CLIENT_ID`, `HOTMART_CLIENT_SECRET`, `HOTMART_BASIC_TOKEN`: credenciais OAuth2.
- `HOTMART_ENV`: `sandbox` (padrão seguro) ou `production`.
- `HOTMART_WEBHOOK_HOTTOK`: token para validação de webhooks (`hotmart.VerifyWebhook`).

### Testes offline com `hotmarttest`

Use `github.com/promovaweb/go-sdk/connectors/hotmart/hotmarttest` para subir um servidor fake em memória com OAuth2 e endpoints simulados, sem chamar a API real da Hotmart.

## Uso do servidor MCP (`connectors/hotmart/mcp`)

O submódulo `connectors/hotmart/mcp` expõe o módulo Hotmart pronto para acoplar em qualquer servidor `go-sdk/mcp` (STDIO ou Streamable HTTP) e inclui exemplos executáveis em `examples/stdio` e `examples/http`.

- **Perfil padrão**: somente leitura, focado em consultas de vendas, assinaturas, produtos e Club.
- **Grupos isolados**: operações sensíveis ou financeiras (como reembolso e cancelamento) ficam em `IsolatedGroups` e exigem habilitação explícita e confirmação vinculada à prévia.
- **Multi-conta**: suporta múltiplas contas Hotmart via `mcp/accounts` com ambiente (`sandbox` ou `production`) explícito.

## Verificação

```bash
cd connectors/hotmart && go vet ./... && go test -race ./...
cd connectors/hotmart/mcp && go vet ./... && go test -race ./...
```
