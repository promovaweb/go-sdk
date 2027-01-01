# Connector Mautic (`connectors/mautic`)

O connector Mautic integra a API REST v1 do Mautic (compatível com Mautic 5, 6 e 7) em Go com zero dependências externas, usando apenas a biblioteca padrão.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/connectors/mautic
```

## Cliente Go (`connectors/mautic`)

O pacote `mautic` cobre contatos, empresas, segmentos, campanhas, e-mails, formulários, pontos, ativos, páginas, webhooks, campos personalizados, relatórios, arquivos e rastreamento (`mtc.js` e sessões), com autenticação via Basic Auth, Bearer Token ou OAuth 2.0 (`ClientCredentials` e `RefreshTokenSource`), proteção de segredos com `Secret`, paginação, retry com backoff apenas em leituras seguras, rate limit e validação de webhooks.

Como o Mautic é auto-hospedado, a URL base é obrigatória via `WithBaseURL` ou pela variável de ambiente `MAUTIC_BASE_URL`. HTTP sem TLS é rejeitado fora de loopback, salvo quando `WithAllowInsecureHTTP` é habilitado explicitamente.

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/promovaweb/go-sdk/connectors/mautic"
)

func main() {
	client, err := mautic.NewClient(
		mautic.WithBaseURL("https://mautic.example.com"),
		mautic.WithAuth(mautic.BasicAuth("api-user", mautic.NewSecret("secret"))),
	)
	if err != nil {
		log.Fatal(err)
	}

	contacts, err := client.Contacts.List(context.Background(), &mautic.ListOptions{Limit: 10})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("contatos retornados: %d\n", len(contacts.Contacts))
}
```

### Variáveis de ambiente (`NewClientFromEnv`)

- `MAUTIC_BASE_URL`: URL da instância Mautic (preserva subpaths e normaliza `/api`).
- `MAUTIC_ACCESS_TOKEN`: token Bearer pré-emitido.
- `MAUTIC_CLIENT_ID` e `MAUTIC_CLIENT_SECRET`: credenciais OAuth 2.0 (client credentials).
- `MAUTIC_USERNAME` e `MAUTIC_PASSWORD`: credenciais HTTP Basic Auth.
- `MAUTIC_TIMEOUT`: duração por tentativa no formato `time.ParseDuration` (por exemplo, `30s`).
- `MAUTIC_ALLOW_INSECURE_HTTP`: habilita HTTP sem TLS fora de loopback quando definido como `true`.

### Testes offline com `mautictest`

Para testes 100% offline sem acessar uma instância real, use `github.com/promovaweb/go-sdk/connectors/mautic/mautictest`, que fornece um servidor HTTP em memória com rotas da API v1, OAuth 2.0 e gerador de webhooks assinados.

Exemplos executáveis ficam em `connectors/mautic/examples/` (`basic`, `oauth2`, `tracking` e `webhook`).

## Verificação

```bash
cd connectors/mautic && go vet ./... && go test -race ./...
```

Todos os testes rodam 100% offline, sem chamadas a instâncias reais do Mautic.
