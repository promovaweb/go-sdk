# Módulo `mail`

O módulo `github.com/promovaweb/go-sdk/infra/mail` oferece uma abstração de envio de e-mails transacionais escrita exclusivamente com a biblioteca padrão do Go (`go 1.27`, zero dependências externas).

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/mail
```

- **Import path:** `github.com/promovaweb/go-sdk/infra/mail`
- **Go:** `1.27+`
- **Dependências externas:** nenhuma.

---

## Visão Geral

O pacote organiza o envio transacional em quatro blocos independentes:

1. **Modelo e validação (`Message`, `Attachment`, `Result`, `Mailer`):** valida endereços com `net/mail.ParseAddress`, exige remetente, destinatário, assunto e corpo, e bloqueia injeção de cabeçalho (`\r`/`\n`) com `ErrHeaderInjection`.
2. **Construção MIME (`BuildMIME`):** gera payloads RFC 5322 com `quoted-printable`, `multipart/alternative` (texto + HTML) e `multipart/mixed` com anexos em base64.
3. **Transportes (`SMTPMailer` e `MemoryMailer`):** `SMTPMailer` entrega via `net/smtp` (suportando STARTTLS, TLS implícito e injeção de `DialAndSendFunc` para testes offline); `MemoryMailer` registra clones defensivos em memória de forma segura para concorrência.
4. **Templates (`TemplateRenderer`):** registra e executa pares `text/template` e `html/template` com escape automático de HTML.

---

## Segurança e Proteção contra Header Injection

Antes de qualquer envio ou codificação MIME, `Message.Validate()` verifica todos os campos de cabeçalho (`From`, `To`, `CC`, `BCC`, `ReplyTo`, `Subject`, chaves e valores de `Headers`, além de `Filename` e `ContentType` de cada `Attachment`). Qualquer ocorrência de `\r` ou `\n` retorna `ErrHeaderInjection`.

Além disso:

- Cabeçalhos `Bcc` nunca são emitidos no payload MIME gerado por `BuildMIME`, aparecendo apenas no envelope SMTP (`AllRecipients()`).
- `MemoryMailer` clona mensagens na entrada e na saída (`Message.Clone()`), evitando data races e mutações acidentais em testes concorrentes.

---

## Exemplos Práticos

### Construção MIME com Anexos

```go
raw, err := mail.BuildMIME(mail.Message{
	From:    "Faturamento <billing@acme.com>",
	To:      []string{"cliente@acme.com"},
	Subject: "Fatura de Janeiro",
	Text:    "Sua fatura está em anexo.",
	HTML:    "<p>Sua fatura está em anexo.</p>",
	Attachments: []mail.Attachment{
		{
			Filename:    "fatura.pdf",
			ContentType: "application/pdf",
			Content:     pdfBytes,
		},
	},
})
```

### Testes 100% Offline com `MemoryMailer`

```go
func TestSendWelcome(t *testing.T) {
	mailer := mail.NewMemoryMailer()

	_, err := mailer.Send(context.Background(), mail.Message{
		From:    "noreply@acme.com",
		To:      []string{"ana@acme.com"},
		Subject: "Bem-vinda",
		Text:    "Olá Ana!",
	})
	if err != nil {
		t.Fatal(err)
	}

	last, ok := mailer.Last()
	if !ok || last.Subject != "Bem-vinda" {
		t.Fatalf("mensagem inesperada: %+v", last)
	}
}
```

### Testes Offline de `SMTPMailer` com Transporte Injetado

```go
smtpMailer, err := mail.NewSMTPMailer(mail.SMTPConfig{
	Host:     "smtp.acme.test",
	Username: "apikey",
	Password: "secret",
})
if err != nil {
	t.Fatal(err)
}

smtpMailer.WithDialAndSend(func(ctx context.Context, addr string, auth smtp.Auth, from string, to []string, raw []byte) error {
	// Valide addr, from, to e raw sem abrir conexão externa.
	return nil
})
```
