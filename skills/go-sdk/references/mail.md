# Usar `mail`

O módulo `github.com/promovaweb/go-sdk/infra/mail` fornece envio de e-mails
transacionais, codificação MIME, renderização de templates e testes offline
usando apenas a biblioteca padrão do Go (stdlib pura).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/mail
```

## Interface e tipos principais

- `mail.Mailer`: interface com `Send(ctx context.Context, msg Message) (Result, error)`.
- `mail.Message`: `From`, `To`, `CC`, `BCC`, `ReplyTo`, `Subject`, `Text`, `HTML`, `Headers`, `Attachments`.
- `mail.Attachment`: `Filename`, `ContentType`, `Content []byte`.
- `mail.Result`: `MessageID`, `AcceptedAt time.Time`.

`Message.Validate()` exige remetente válido, ao menos um destinatário, assunto,
corpo (`Text` ou `HTML`) e rejeita `\r`/`\n` em cabeçalhos e anexos com
`mail.ErrHeaderInjection`.

## Envio e testes offline

Use `mail.NewMemoryMailer()` em testes unitários (thread-safe, com `Messages()`,
`Last()`, `Reset()` e `SetError(err)`). Em produção, use `mail.NewSMTPMailer(cfg)`.
Para testar `SMTPMailer` sem rede, injete um transporte falso com
`WithDialAndSend(...)`.

```go
mailer := mail.NewMemoryMailer()
res, err := mailer.Send(ctx, mail.Message{
	From:    "noreply@acme.com",
	To:      []string{"ana@acme.com"},
	Subject: "Bem-vinda",
	Text:    "Olá Ana!",
})
```

## Templates e MIME

- `mail.NewTemplateRenderer()`: registra pares `text/template` e `html/template` via `Register(name, textTmpl, htmlTmpl)` e renderiza com `Render(name, data)` ou `RenderMessage(name, data, base)`.
- `mail.BuildMIME(msg)`: gera payload RFC 5322 em `text/plain`, `text/html`, `multipart/alternative` (texto + HTML) ou `multipart/mixed` (com anexos em base64), omitindo `Bcc` dos cabeçalhos.
