# `infra/notify`

Central de notificações multi-canal do **Promovaweb Go SDK**. Fornece persistência opcional em banco via `NotificationStore` SQL (`Migrations() fs.FS`), sino in-app (`ReadAt`/`UnreadCount`) e despacho para canais plugáveis: [`mail`](notify-mail.md), [`orkesio`](notify-orkesio.md), [`discord`](notify-discord.md) e [`googlechat`](notify-googlechat.md).

## Visão Geral e Casos de Uso

Use `infra/notify` quando precisar de:

- Centralizar notificações in-app (sino de alertas no frontend) com controle de lidas/não lidas (`ReadAt`, `UnreadCount`).
- Disparar o mesmo evento para múltiplos canais (e-mail, WhatsApp via Orkesio, Discord, Google Chat).
- Persistir histórico de entregas e falhas por canal usando migrations SQL embutidas (`Migrations() fs.FS`).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/notify
```

Drivers opcionais:

```bash
go get github.com/promovaweb/go-sdk/infra/notify/driver/mail
go get github.com/promovaweb/go-sdk/infra/notify/driver/orkesio
go get github.com/promovaweb/go-sdk/infra/notify/driver/discord
go get github.com/promovaweb/go-sdk/infra/notify/driver/googlechat
```

## Exemplos Completos de Código em Go

### 1. Notificação multi-canal com `MemoryStore`

```go
package main

import (
	"context"
	"log"

	"github.com/promovaweb/go-sdk/infra/notify"
)

func sendWelcome(ctx context.Context, hub *notify.Hub, userID string) error {
	return hub.Send(ctx, notify.Notification{
		Recipient: userID,
		Title:     "Bem-vindo!",
		Body:      "Sua conta está pronta para uso.",
		Channels:  []string{"inapp", "mail"},
	})
}
```

## Migrations SQL & Persistência

O pacote expõe `Migrations() fs.FS` com o schema SQL para tabelas de notificações e entregas por canal, compatível com `infra/db.Migrator`.

## Referência Completa da API

- `Notification`: mensagem com destinatário, título, corpo, metadados e canais.
- `NotificationStore`: interface de persistência (suporta `ReadAt` e `UnreadCount`).
- `Migrations() fs.FS`: migrations SQL embutidas para persistência.
- Interface `Channel`: contrato implementado pelos drivers `mail`, `orkesio`, `discord` e `googlechat`.

## Testes Offline

```bash
go test -race ./infra/notify/...
```

## Links Relacionados

- Driver Mail: [`notify-mail.md`](notify-mail.md)
- Driver Orkesio (WhatsApp): [`notify-orkesio.md`](notify-orkesio.md)
- Driver Discord: [`notify-discord.md`](notify-discord.md)
- Driver Google Chat: [`notify-googlechat.md`](notify-googlechat.md)
- Código-fonte: [`infra/notify`](../../infra/notify/README.md)
