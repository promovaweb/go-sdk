# Primeiros passos

Este pacote executa todas as 50 ferramentas do toolkit Google Calendar através da [Composio](https://composio.dev). Você precisa de uma conta na Composio, uma chave de API (`COMPOSIO_API_KEY`) e uma conta Google conectada com permissão de Agenda.

## Instalação

Requer Go 1.26.0 ou mais novo:

```bash
go get github.com/promovaweb/go-sdk/connectors/composio/google-calendar@latest
```

## Variáveis de ambiente

| Variável | Obrigatória | Descrição |
| --- | --- | --- |
| `COMPOSIO_API_KEY` | Sim (em `NewClientFromEnv`) | Chave de API do projeto na Composio. |
| `COMPOSIO_GOOGLECALENDAR_CONNECTED_ACCOUNT_ID` | Não | ID da conta Google Agenda conectada (`ca_...`). |
| `COMPOSIO_GOOGLECALENDAR_USER_ID` | Não | ID do usuário final na Composio. |
| `COMPOSIO_GOOGLECALENDAR_VERSION` | Não | Sobrescreve `DefaultVersion` (`20261221_00`). |
| `COMPOSIO_CONFIRM_WRITE` | Só em exemplos de escrita | Defina como `yes` para liberar criação ou alteração nos exemplos. |

## Primeira chamada com `NewClientFromEnv`

```go
package main

import (
	"context"
	"fmt"
	"os"
	"time"

	calendar "github.com/promovaweb/go-sdk/connectors/composio/google-calendar"
)

func main() {
	cal, err := calendar.NewClientFromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	res, err := cal.UpcomingEvents(context.Background(), calendar.UpcomingEventsRequest{
		From:       time.Now().UTC(),
		MaxResults: 5,
		TimeZone:   "America/Sao_Paulo",
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	for _, ev := range res.Events {
		fmt.Printf("%s | %s (dia inteiro=%v)\n", ev.Start.Format(time.RFC3339), ev.Summary, ev.AllDay)
	}
}
```

## Compartilhar um `*composio.Client`

Quando a aplicação usa mais de um pacote sobre o Composio, crie o cliente base uma única vez e passe para `calendar.NewClient`:

```go
base, err := composio.NewClient(
	composio.WithAPIKey(composio.NewSecret(os.Getenv("COMPOSIO_API_KEY"))),
)
if err != nil {
	return err
}

cal, err := calendar.NewClient(base,
	calendar.WithConnectedAccountID("ca_sua_conta"),
)
```
