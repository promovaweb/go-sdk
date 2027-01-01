# Primeiros passos

Este guia mostra como instalar o pacote `notion-composio-sdk-go`, configurar as variáveis de ambiente da Composio e executar a primeira chamada contra o Notion.

## Pré-requisitos

- Go 1.26.0 ou superior.
- Uma conta ativa na [Composio](https://composio.dev) com chave de API (`COMPOSIO_API_KEY`).
- Uma conta Notion conectada na Composio (veja [Conectar conta no Composio](connect-account.md)).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/connectors/composio/notion@latest
```

## Variáveis de ambiente

```bash
export COMPOSIO_API_KEY="sua-chave-composio"
export COMPOSIO_NOTION_CONNECTED_ACCOUNT_ID="ca_sua_conta"
```

Variáveis opcionais:

- `COMPOSIO_NOTION_USER_ID`: identificador do usuário final na Composio.
- `COMPOSIO_NOTION_VERSION`: sobrescreve a versão fixada do toolkit (`DefaultVersion = "20261211_00"`).

## Início rápido com `NewClientFromEnv`

```go
package main

import (
	"context"
	"fmt"
	"log"

	notion "github.com/promovaweb/go-sdk/connectors/composio/notion"
)

func main() {
	client, err := notion.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	res, _, err := client.Search(context.Background(), notion.SearchInput{
		Query:      "Roadmap",
		ObjectType: "page",
	})
	if err != nil {
		log.Fatal(err)
	}

	for _, item := range res.Items {
		fmt.Printf("%s — %s\n", item.Title, item.URL)
	}
}
```

## Reaproveitando um `*composio.Client`

Para usar o mesmo cliente base da Composio em vários serviços, crie `*composio.Client` uma vez e passe para `notion.NewClient`:

```go
base, err := composio.NewClientFromEnv()
if err != nil {
	log.Fatal(err)
}

client, err := notion.NewClient(
	base,
	notion.WithConnectedAccountID("ca_sua_conta"),
	notion.WithVersion(notion.DefaultVersion),
)
if err != nil {
	log.Fatal(err)
}
```
