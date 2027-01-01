# Primeiros passos

Este pacote executa as 22 ferramentas do toolkit `TIKTOK` da [Composio](https://composio.dev) usando [composio-sdk-go](https://github.com/promovaweb/go-sdk/connectors/composio).

## Pré-requisitos

1. Go 1.26.0 ou mais novo.
2. Conta na Composio com chave de API (`COMPOSIO_API_KEY`).
3. Conta do TikTok conectada na Composio (`COMPOSIO_TIKTOK_CONNECTED_ACCOUNT_ID`).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/connectors/composio/tiktok@latest
```

## Criar o cliente a partir do ambiente

```go
package main

import (
	"context"
	"fmt"
	"log"

	tiktok "github.com/promovaweb/go-sdk/connectors/composio/tiktok"
)

func main() {
	client, err := tiktok.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	summary, err := client.RecentVideosSummary(context.Background(), tiktok.RecentVideosInput{
		PageSize: 10,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Vídeos públicos encontrados: %d\n", len(summary.Videos))
}
```

## Compartilhar uma conexão Composio entre vários pacotes

```go
base, err := composio.NewClientFromEnv()
if err != nil {
	log.Fatal(err)
}
client, err := tiktok.NewClient(
	base,
	tiktok.WithConnectedAccountID("ca_sua_conta"),
	tiktok.WithVersion(tiktok.DefaultVersion),
)
```

## Variáveis de ambiente

| Variável | Obrigatória | Função |
| --- | --- | --- |
| `COMPOSIO_API_KEY` | Sim (em `NewClientFromEnv`) | Chave da plataforma Composio |
| `COMPOSIO_TIKTOK_CONNECTED_ACCOUNT_ID` | Não | ID da conta TikTok conectada na Composio |
| `COMPOSIO_TIKTOK_USER_ID` | Não | ID do usuário final na Composio |
| `COMPOSIO_TIKTOK_VERSION` | Não | Sobrescreve `DefaultVersion` (`20261228_00`) |
