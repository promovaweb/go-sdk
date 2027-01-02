# `notifymail` — Driver de E-mail para `infra/notify`

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/infra/notify/driver/mail.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/infra/notify/driver/mail)

O pacote `notifymail` implementa `notify.Channel` sobre o módulo `infra/mail`, permitindo que notificações despachadas pelo `notify.Router` sejam entregues por e-mail transacional sem dependências externas.

---

<!-- apoio:inicio -->
<!-- markdownlint-capture -->
<!-- markdownlint-disable MD013 MD033 -->

## Apoio

Este projeto é aberto e gratuito. Obrigado às empresas que apoiam o trabalho da Promovaweb e ajudam a manter este repositório.

<table>
  <tr>
    <td width="50%" align="center" valign="top">
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk" rel="sponsored noopener"><img src="https://media.promovaweb.com/apoiadores/staycloud.png" alt="StayCloud: feche o notebook, seus agentes continuam no servidor. VPS em São Paulo, com acesso root e NVMe."></a><br><br>
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk" rel="sponsored noopener"><strong>StayCloud</strong></a><br>
      VPS no Brasil para aplicações e agentes de código.<br>
      <sub>Link de afiliado: a Promovaweb recebe comissão pelas contratações.</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk"><img src="https://media.promovaweb.com/apoiadores/orkesio.png" alt="Orkesio: uma chamada de API, mensagem entregue no WhatsApp. API de WhatsApp com suporte humano."></a><br><br>
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/notify/driver/mail
```

- **Módulo:** `github.com/promovaweb/go-sdk/infra/notify/driver/mail`
- **Pacote:** `notifymail`
- **Versão mínima do Go:** `go 1.27`
- **Dependências:** `infra/notify` e `infra/mail` (zero dependências externas).

---

## Uso Básico

```go
package main

import (
	"context"
	"log"

	"github.com/promovaweb/go-sdk/infra/mail"
	"github.com/promovaweb/go-sdk/infra/notify"
	notifymail "github.com/promovaweb/go-sdk/infra/notify/driver/mail"
)

func main() {
	mailer := mail.NewMemoryMailer()

	mailCh, err := notifymail.New(notifymail.Config{
		Mailer:        mailer,
		From:          "noreply@acme.com",
		DefaultTo:     []string{"ops@acme.com"},
		SubjectPrefix: "[ACME]",
	})
	if err != nil {
		log.Fatal(err)
	}

	router, err := notify.NewRouter(mailCh)
	if err != nil {
		log.Fatal(err)
	}

	_, err = router.Dispatch(
		context.Background(),
		notify.Recipient{ID: "usr_01", Email: "ana@acme.com"},
		notify.Notification{
			Subject: "Fatura confirmada",
			Body:    "Recebemos o pagamento da fatura #1042.",
		},
	)
	if err != nil {
		log.Fatal(err)
	}
}
```

---

## Resolução de Destinatários

O canal resolve os destinatários na seguinte ordem de prioridade:

1. `Notification.Metadata["email"]` (aceita um endereço ou múltiplos separados por vírgula).
2. `Recipient.Email`.
3. `Recipient.Address["email"]`.
4. `Config.DefaultTo`.

Se nenhum endereço for encontrado, `Send` retorna `ErrNoRecipients`.

---

## Testes

```bash
cd infra/notify/driver/mail && go vet ./... && go test -race -v ./...
```

---

## Licença

MIT
