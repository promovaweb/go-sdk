# Connector Eduzz (`connectors/eduzz`)

O connector Eduzz integra a API Pública da Eduzz (`https://api.eduzz.com`) em Go com zero dependências externas, usando apenas a biblioteca padrão.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/connectors/eduzz
```

## Cliente Go (`connectors/eduzz`)

O pacote `eduzz` cobre `Accounts`, `MyEduzz` (vendas, assinaturas, catálogo e financeiro), `Webhooks`, `Sun`, `Nutror`, `Alpaclass`, `Blinket`, `HeyCamp` e `SafeVideo`, além do fluxo OAuth 2.0 e da validação de eventos de webhook.

Principais recursos do cliente:
- Autenticação via Bearer estático, OAuth 2.0 `client_credentials` (corpo JSON) e `authorization_code` (`AuthorizeURL` e `ExchangeCode`), com suporte a `TokenStore` compartilhado para respeitar o limite de um único token ativo por aplicativo.
- Credenciais e segredos de webhook (`WebhookSecret.Secret`, `originSecret`) protegidos em `Secret`, com redação automática em erros da API e do endpoint de token.
- Valores monetários em `Money` e `Decimal` sem `float64`, filtros de data em UTC com sufixo `Z` e preservação de campos extras em `Extra`.
- Escritas que afetam cobrança, apagam dados ou enviam e-mails não fazem retry automático; `ErrWriteResponseUnreadable` sinaliza escrita aceita com resposta ilegível.
- Paginação com `Page[T]` (`page`/`itemsPerPage`) e iteradores `iter.Seq2`, controle de rate limit e validação de webhooks por `x-signature` HMAC-SHA256 em tempo constante.

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/promovaweb/go-sdk/connectors/eduzz"
)

func main() {
	client, err := eduzz.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	me, err := client.Accounts.Me(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(me.Name)
}
```

### Variáveis de ambiente (`NewClientFromEnv`)

- `EDUZZ_ACCESS_TOKEN`: token Bearer da conta Eduzz.
- `EDUZZ_BASE_URL`: sobrescreve a URL base padrão (`https://api.eduzz.com`).
- `EDUZZ_TIMEOUT`: duração por tentativa no formato `time.ParseDuration` (por exemplo, `30s`).

### Testes offline com `eduzztest`

Para testes 100% offline sem acessar a API real, use `github.com/promovaweb/go-sdk/connectors/eduzz/eduzztest`, que fornece um servidor HTTP em memória compatível com a API da Eduzz e auxiliares de webhook.

Exemplos executáveis ficam em `connectors/eduzz/examples/` (`basic`, `oauth2` e `webhook`).

## Verificação

```bash
cd connectors/eduzz && go vet ./... && go test -race ./...
```

Todos os testes rodam 100% offline, sem chamadas à API real da Eduzz.
