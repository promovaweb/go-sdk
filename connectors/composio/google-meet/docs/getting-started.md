# Primeiros passos

Este guia mostra como instalar o pacote `meet`, configurar as credenciais da Composio e executar as tarefas mais comuns do Google Meet.

## Requisitos

- Go `1.26.0` ou superior.
- Conta e chave de API da [Composio](https://composio.dev).
- Uma conta Google Meet conectada na Composio (veja [Conectar conta no Composio](connect-account.md)).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/connectors/composio/google-meet@latest
```

## Configuração por variáveis de ambiente

Defina as variáveis conforme [`.env.example`](../.env.example):

```bash
export COMPOSIO_API_KEY="sua-chave-composio"
export COMPOSIO_GOOGLEMEET_CONNECTED_ACCOUNT_ID="ca_sua_conta"
```

## Início rápido com `NewClientFromEnv`

```go
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	meet "github.com/promovaweb/go-sdk/connectors/composio/google-meet"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	client, err := meet.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	latest, err := client.LatestConference(ctx, meet.LatestConferenceRequest{})
	if err != nil {
		log.Fatal(err)
	}

	report, err := client.AttendanceReport(ctx, meet.AttendanceRequest{
		ConferenceRecordID: latest.Conference.ID,
	})
	if err != nil {
		log.Fatal(err)
	}

	for _, entry := range report.Entries {
		fmt.Printf("%s: %s (em andamento=%v)\n", entry.DisplayName, entry.TotalDuration, entry.Ongoing)
	}
}
```

## Compartilhando a conexão com outros pacotes Composio

Se a sua aplicação usa mais de um serviço pelo Composio (por exemplo, Google Meet e Google Drive), crie um único `*composio.Client` e passe-o para `meet.NewClient`:

```go
base, err := composio.NewClientFromEnv()
if err != nil {
	return err
}
meetClient, err := meet.NewClient(
	base,
	meet.WithConnectedAccountID("ca_meet_123"),
)
```

## Próximos passos

- Veja os [5 exemplos executáveis](../examples/README.md).
- Consulte a [lista das 25 ferramentas e dos 6 atalhos](tools.md).
