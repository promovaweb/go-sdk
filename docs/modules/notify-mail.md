# `infra/notify/driver/mail`

Driver de e-mail para `infra/notify`. Conecta a central de notificações multi-canal a qualquer `infra/mail.Mailer` (`MemoryMailer`, `SMTPMailer`, Resend, MailerSend ou AWS SES).

## Visão Geral e Casos de Uso

- Reaproveita o mesmo `mail.Mailer` já configurado na aplicação.
- Permite trocar o provedor de e-mail sem alterar o código de notificações.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/notify/driver/mail
```

## Exemplo em Go

```go
package main

import (
	"github.com/promovaweb/go-sdk/infra/mail"
	notifymail "github.com/promovaweb/go-sdk/infra/notify/driver/mail"
)

func newMailChannel(mailer mail.Mailer) *notifymail.Channel {
	return notifymail.New(mailer, notifymail.Config{
		From: "no-reply@example.com",
	})
}
```

## Testes Offline

Use `mail.NewMemoryMailer()` para testar envios sem rede:

```bash
go test -race ./infra/notify/driver/mail/...
```

## Links Relacionados

- Núcleo `infra/notify`: [`notify.md`](notify.md)
- Núcleo `infra/mail`: [`mail.md`](mail.md)
