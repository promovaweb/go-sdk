# Primeiros passos

O pacote `youtube` executa as 113 ações do toolkit YouTube da Composio com tipos em Go, validação de parâmetros obrigatórios e atalhos para as operações mais usadas.

## Pré-requisitos

- Go 1.26.0 ou superior.
- Conta na [Composio](https://composio.dev) e chave de API (`COMPOSIO_API_KEY`).
- Conta do YouTube conectada na Composio (veja [connect-account.md](connect-account.md)).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/connectors/composio/youtube@latest
```

## Criando o cliente

Use `NewClientFromEnv()` para ler `COMPOSIO_API_KEY` e os padrões opcionais do YouTube (`COMPOSIO_YOUTUBE_CONNECTED_ACCOUNT_ID`, `COMPOSIO_YOUTUBE_USER_ID`, `COMPOSIO_YOUTUBE_VERSION`):

```go
package main

import (
	"context"
	"fmt"
	"log"

	youtube "github.com/promovaweb/go-sdk/connectors/composio/youtube"
)

func main() {
	client, err := youtube.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	stats, err := client.VideoStats(context.Background(), youtube.VideoStatsInput{
		VideoIDs: []string{"dQw4w9WgXcQ"},
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, v := range stats.Videos {
		if v.ViewCount != nil {
			fmt.Printf("%s: %d visualizações\n", v.Title, *v.ViewCount)
		}
	}
}
```

Para compartilhar a mesma conexão HTTP e chave da Composio entre vários pacotes (YouTube, Gmail, Drive, etc.), crie um `*composio.Client` uma única vez e passe-o para `youtube.NewClient(base, opts...)`.

## Exemplos prontos

Veja os cinco exemplos executáveis em [`examples/README.md`](../examples/README.md). Todos os exemplos que alteram dados no canal exigem `COMPOSIO_CONFIRM_WRITE=yes`.
