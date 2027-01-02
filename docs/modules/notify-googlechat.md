# `infra/notify/driver/googlechat`

Driver Google Chat (Incoming Webhook) para `infra/notify`. Envia notificações e alertas diretamente para espaços do Google Chat em Go puro.

## Visão Geral e Casos de Uso

- Alertas internos de equipe em Google Workspace.
- Integração com `infra/notify` e callbacks de falha do `infra/scheduler`.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/notify/driver/googlechat
```

## Exemplo em Go

```go
package main

import (
	"log"
	"os"

	notifygchat "github.com/promovaweb/go-sdk/infra/notify/driver/googlechat"
)

func newGoogleChatChannel() *notifygchat.Channel {
	ch, err := notifygchat.New(notifygchat.Config{
		WebhookURL: os.Getenv("GOOGLE_CHAT_WEBHOOK_URL"),
	})
	if err != nil {
		log.Fatal(err)
	}
	return ch
}
```

## Testes Offline

```bash
go test -race ./infra/notify/driver/googlechat/...
```

## Links Relacionados

- Núcleo `infra/notify`: [`notify.md`](notify.md)
- Driver Discord: [`notify-discord.md`](notify-discord.md)
