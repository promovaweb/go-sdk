# `infra/mail` — E-mails Transacionais e MIME

Abstração de envio de e-mails transacionais em **Go puro (stdlib)**. Inclui validação rigorosa contra *header injection*, construção MIME RFC 5322 (texto, HTML e anexos em base64), templates com escape automático e `MemoryMailer` para testes 100% offline.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/mail
```

Import path: `github.com/promovaweb/go-sdk/infra/mail` (zero dependências externas).

## Quando Usar e Integrações

- **E-mails transacionais**: boas-vindas, redefinição de senha, faturas e alertas operacionais.
- **Testes determinísticos**: use `MemoryMailer` em testes unitários ou injete `WithDialAndSend` no `SMTPMailer`.
- **Integrações recomendadas**:
  - `infra/pdf`: enviar faturas e relatórios como `mail.Attachment`.
  - `infra/queue`: enfileirar envios em background para não bloquear requisições HTTP.
  - `infra/notify`: acionar canal de e-mail em alertas do `scheduler`.

## Exemplo Completo de Uso

```go
package main

import (
	"context"
	"fmt"
	"net/smtp"

	"github.com/promovaweb/go-sdk/infra/mail"
)

func main() {
	ctx := context.Background()
	renderer := mail.NewTemplateRenderer()
	_ = renderer.Register("welcome",
		"Olá {{.Name}}! Bem-vinda à Acme.",
		"<p>Olá <strong>{{.Name}}</strong>! Bem-vinda à Acme.</p>",
	)

	msg, err := renderer.RenderMessage("welcome", map[string]string{"Name": "Ana"}, mail.Message{
		From:    "noreply@acme.com",
		To:      []string{"ana@acme.com"},
		Subject: "Bem-vinda",
		Attachments: []mail.Attachment{
			{Filename: "guia.txt", ContentType: "text/plain", Content: []byte("guia")},
		},
	})
	if err != nil {
		panic(err)
	}

	mailer := mail.NewMemoryMailer()
	res, err := mailer.Send(ctx, msg)
	if err != nil {
		panic(err)
	}
	fmt.Printf("enviado id=%s em=%s\n", res.MessageID, res.AcceptedAt)

	// Produção (SMTP com transporte injetável para testes):
	smtpMailer, _ := mail.NewSMTPMailer(mail.SMTPConfig{
		Host: "smtp.acme.test", Username: "apikey", Password: "secret",
	})
	smtpMailer.WithDialAndSend(func(ctx context.Context, addr string, auth smtp.Auth, from string, to []string, raw []byte) error {
		return nil
	})
}
```

## Principais Tipos, Funções e Erros

### Tipos e Interface

- `Mailer`: interface com `Send(ctx context.Context, msg Message) (Result, error)`.
- `Message`: `From`, `To`, `CC`, `BCC`, `ReplyTo`, `Subject`, `Text`, `HTML`, `Headers`, `Attachments`.
  - `Validate() error`, `AllRecipients() []string`, `Clone() Message`.
- `Attachment`: `Filename`, `ContentType`, `Content []byte`.
- `Result`: `MessageID`, `AcceptedAt time.Time`.

### Mailers e Templates

- `NewMemoryMailer()`: thread-safe, clona mensagens defensivamente (`Messages()`, `Last()`, `Reset()`, `SetError(err)`).
- `NewSMTPMailer(cfg SMTPConfig)`: entrega via `net/smtp` (STARTTLS / TLS implícito) com `WithDialAndSend(...)`.
- `NewTemplateRenderer()`: `Register(name, textTmpl, htmlTmpl)`, `Render(name, data)`, `RenderMessage(name, data, base)`.
- `BuildMIME(msg Message) ([]byte, error)`: gera RFC 5322 em `text/plain`, `text/html`, `multipart/alternative` ou `multipart/mixed`, omitindo `Bcc` dos cabeçalhos.

### Erros e Segurança

- `ErrHeaderInjection`: bloqueia `\r` ou `\n` em `From`, `To`, `CC`, `BCC`, `ReplyTo`, `Subject`, `Headers`, `Filename` e `ContentType`.
- `Message.Validate()` exige remetente válido, ao menos um destinatário, assunto e corpo (`Text` ou `HTML`).

## Verificação Offline

```bash
cd infra/mail && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

## Referências

- README: https://github.com/promovaweb/go-sdk/blob/main/infra/mail/README.md
- Guia completo: https://github.com/promovaweb/go-sdk/blob/main/docs/modules/mail.md
