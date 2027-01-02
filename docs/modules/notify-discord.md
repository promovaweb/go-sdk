# `infra/notify/driver/discord`

Driver Discord (Incoming Webhook) para `infra/notify`. Envia alertas, erros operacionais e eventos de negócio diretamente para canais do Discord em Go puro.

## Visão Geral e Casos de Uso

- Notificações de deploy, falhas do `infra/scheduler` (`OnFailure`/`OnRecovery`) e alertas de vendas.
- Zero dependências externas (HTTP puro da stdlib).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/notify/driver/discord
```

## Exemplo em Go

```go
package main

import (
	"log"
	"os"

	notifydiscord "github.com/promovaweb/go-sdk/infra/notify/driver/discord"
)

func newDiscordChannel() *notifydiscord.Channel {
	ch, err := notifydiscord.New(notifydiscord.Config{
		WebhookURL: os.Getenv("DISCORD_WEBHOOK_URL"),
	})
	if err != nil {
		log.Fatal(err)
	}
	return ch
}
```

## Testes Offline

```bash
go test -race ./infra/notify/driver/discord/...
```

## Links Relacionados

- Núcleo `infra/notify`: [`notify.md`](notify.md)
- Driver Google Chat: [`notify-googlechat.md`](notify-googlechat.md)
