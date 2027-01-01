# Primeiros passos

Este pacote executa todas as chamadas do Zoom pela [Composio](https://composio.dev). Você precisa de uma conta na Composio, uma chave de API (`COMPOSIO_API_KEY`) e uma conta Zoom conectada.

## Instalação

Requer Go 1.26.0 ou superior:

```bash
go get github.com/promovaweb/go-sdk/connectors/composio/zoom@latest
```

## Variáveis de ambiente

Configure no mínimo `COMPOSIO_API_KEY`. As variáveis opcionais definem o padrão do toolkit Zoom:

```bash
export COMPOSIO_API_KEY="sua-chave-composio"
export COMPOSIO_ZOOM_CONNECTED_ACCOUNT_ID="ca_sua_conta_zoom"
export COMPOSIO_ZOOM_USER_ID="usr_seu_usuario"
export COMPOSIO_ZOOM_VERSION="20261210_00"
```

## Criando o cliente

Para um único serviço, use `NewClientFromEnv`:

```go
package main

import (
	"context"
	"fmt"
	"log"

	zoom "github.com/promovaweb/go-sdk/connectors/composio/zoom"
)

func main() {
	client, err := zoom.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	res, err := client.UpcomingMeetings(context.Background(), zoom.UpcomingMeetingsRequest{
		MaxPages: 5,
	})
	if err != nil {
		log.Fatal(err)
	}

	for _, m := range res.Meetings {
		fmt.Printf("%s - %s (%s)\n", m.ID, m.Topic, m.StartTime)
	}
}
```

## Compartilhando a conexão Composio

Se sua aplicação usa vários pacotes sobre a Composio, crie o `*composio.Client` uma vez e compartilhe com `NewClient`:

```go
base, err := composio.NewClientFromEnv()
if err != nil {
	log.Fatal(err)
}

zoomClient, err := zoom.NewClient(
	base,
	zoom.WithConnectedAccountID("ca_sua_conta_zoom"),
	zoom.WithUserID("usr_seu_usuario"),
)
```

## Próximos passos

- [Conectar conta no Composio](connect-account.md)
- [Reuniões, presença, gravações e resumos](meetings.md)
- [Exemplos executáveis](../examples/README.md)
