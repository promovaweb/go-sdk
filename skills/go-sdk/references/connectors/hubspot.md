# Connector HubSpot (`connectors/hubspot`)

O connector HubSpot integra a API REST pública do HubSpot em Go com zero
dependências externas (stdlib pura), cobrindo CRM (Objects, Associations v4,
Pipelines, Owners, Properties), Files v3, OAuth v1 e Webhooks v3.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/connectors/hubspot
```

## Uso do cliente (`connectors/hubspot`)

O pacote `hubspot` suporta autenticação via Private App access token ou OAuth
2.0 com renovação automática (`NewRefreshTokenSource`), proteção de credenciais
com `Secret`, retry com backoff para leituras, rate limit, paginação e
verificação de webhooks (`VerifyWebhookSignature`).

```go
package main

import (
	"context"
	"fmt"
	"log"

	hubspot "github.com/promovaweb/go-sdk/connectors/hubspot"
)

func main() {
	client, err := hubspot.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	contact, _, err := client.Contacts.Get(context.Background(), "501", hubspot.ObjectGetParams{
		Properties: []string{"email", "firstname", "lastname"},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(contact.ID, contact.Properties.String("email"))
}
```

### Variáveis de ambiente

- `HUBSPOT_ACCESS_TOKEN`: token de acesso do Private App ou OAuth 2.0.
- `HUBSPOT_ENVIRONMENT`: ambiente da API (`production` ou `sandbox`).
- `HUBSPOT_BASE_URL`: sobrescreve a URL base da API.
- `HUBSPOT_TIMEOUT`: sobrescreve o timeout por tentativa (formato `time.ParseDuration`, como `30s`).

### Testes offline com `hubspottest`

Use `github.com/promovaweb/go-sdk/connectors/hubspot/hubspottest` para subir um
servidor HTTP falso em memória e testar fluxos do cliente sem chamar a API real
do HubSpot. Exemplos executáveis ficam em `examples/basic`, `examples/oauth2` e
`examples/webhook`.

## Verificação

```bash
cd connectors/hubspot && go vet ./... && go test -race ./...
```
