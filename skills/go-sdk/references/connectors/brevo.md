# Connector Brevo (`connectors/brevo`)

O connector Brevo integra a API v3 da Brevo em Go com zero dependências externas, usando apenas a biblioteca padrão.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/connectors/brevo
```

## Cliente Go (`connectors/brevo`)

O pacote `brevo` cobre e-mail transacional, contatos, campanhas (e-mail, SMS e WhatsApp), remetentes, domínios, webhooks, processos assíncronos, eventos, CRM (empresas, negócios, notas e tarefas), automação, conversas, e-commerce, fidelidade, arquivos e conta principal (`/corporate/*`).

Principais recursos do cliente:
- Credenciais (`api-key`, `partner-key`, senhas e tokens) protegidas em `Secret`, com redação automática de credenciais e dados pessoais em erros.
- `partner-key` restrita às rotas `/corporate/*`.
- Operações que enviam mensagens, consomem créditos ou apagam dados não fazem retry automático; `POST /smtp/email` só repete com `IdempotencyKey` explícita no campo `headers`.
- Tipos precisos: `Decimal` para valores monetários e pontos, `ContactIdentifier`, `Nullable[T]` e preservação de campos extras em `Extra`.
- Paginação, rate limit, `Processes.Wait` para processos assíncronos, upload e download em fluxo e validação de webhooks por token Bearer, HTTP Basic ou faixa de IP (`net/netip`).

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/promovaweb/go-sdk/connectors/brevo"
)

func main() {
	client, err := brevo.NewClient(
		brevo.WithAPIKey(brevo.NewSecret("xkeysib-sua-chave")),
	)
	if err != nil {
		log.Fatal(err)
	}

	account, err := client.Account.Get(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(account.Email)
}
```

### Variáveis de ambiente (`NewClientFromEnv`)

- `BREVO_API_KEY`: chave de API da conta Brevo.
- `BREVO_PARTNER_KEY`: chave de parceiro opcional para rotas de Master Account (`/corporate/*`).
- `BREVO_BASE_URL`: sobrescreve a URL base padrão da API v3.
- `BREVO_TIMEOUT`: duração por tentativa no formato `time.ParseDuration` (por exemplo, `30s`).

### Testes offline com `brevotest`

Para testes 100% offline sem acessar a API real nem disparar mensagens, use `github.com/promovaweb/go-sdk/connectors/brevo/brevotest`, que fornece um servidor HTTP em memória compatível com a API v3.

Exemplos executáveis ficam em `connectors/brevo/examples/` (`basic` e `webhook`).

## Verificação

```bash
cd connectors/brevo && go vet ./... && go test -race ./...
```

Todos os testes rodam 100% offline, sem chamadas à API real da Brevo.
