# `mail` — Envio de E-mails Transacionais em Go Puro

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/mail.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/infra/mail)

O pacote `mail` fornece uma abstração limpa e idiomática para envio de e-mails transacionais, geração de mensagens MIME, renderização de templates (`text/template` e `html/template`) e testes 100% offline, construído **exclusivamente com a biblioteca padrão do Go** (zero dependências externas).

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/mail
```

- **Módulo:** `github.com/promovaweb/go-sdk/infra/mail`
- **Versão mínima do Go:** `go 1.27`
- **Dependências externas:** nenhuma (biblioteca padrão pura do Go).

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

## Uso Básico

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/promovaweb/go-sdk/infra/mail"
)

func main() {
	mailer := mail.NewMemoryMailer()

	res, err := mailer.Send(context.Background(), mail.Message{
		From:    "Acme <noreply@acme.com>",
		To:      []string{"Ana <ana@acme.com>"},
		Subject: "Bem-vinda à Acme",
		Text:    "Olá Ana, sua conta está ativa.",
		HTML:    "<p>Olá <strong>Ana</strong>, sua conta está ativa.</p>",
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Message-ID:", res.MessageID)
}
```

---

## Templates e SMTP

```go
renderer := mail.NewTemplateRenderer()
if err := renderer.Register(
	"reset-password",
	"Seu código de recuperação é {{.Code}}.",
	"<p>Seu código de recuperação é <strong>{{.Code}}</strong>.</p>",
); err != nil {
	log.Fatal(err)
}

msg, err := renderer.RenderMessage("reset-password", map[string]string{"Code": "918273"}, mail.Message{
	From:    "Acme <noreply@acme.com>",
	To:      []string{"ana@acme.com"},
	Subject: "Recuperação de senha",
})
if err != nil {
	log.Fatal(err)
}

smtpMailer, err := mail.NewSMTPMailer(mail.SMTPConfig{
	Host:     "smtp.acme.com",
	Port:     587,
	Username: "apikey",
	Password: "secret",
})
if err != nil {
	log.Fatal(err)
}

_, err = smtpMailer.Send(context.Background(), msg)
```

---

## Referência da API

### Tipos Exportados

- **`Attachment`**
  - `Filename string`: nome do arquivo exibido no cabeçalho `Content-Disposition`.
  - `ContentType string`: tipo MIME do anexo (padrão `application/octet-stream`).
  - `Content []byte`: bytes do arquivo, codificados em base64 no payload MIME.
- **`Message`**
  - `From string`: remetente no formato RFC 5322.
  - `To []string`, `CC []string`, `BCC []string`: destinatários (ao menos um obrigatório).
  - `ReplyTo string`: endereço opcional de resposta.
  - `Subject string`: assunto obrigatório.
  - `Text string`, `HTML string`: corpo em texto simples e/ou HTML (ao menos um obrigatório).
  - `Headers map[string]string`: cabeçalhos customizados.
  - `Attachments []Attachment`: anexos opcionais.
- **`Result`**
  - `MessageID string`: identificador gerado ou preservado no cabeçalho `Message-ID`.
  - `AcceptedAt time.Time`: instante UTC em que o transporte aceitou a mensagem.
- **`Mailer`**
  - `Send(ctx context.Context, msg Message) (Result, error)`: interface principal de envio.
- **`SMTPConfig`**
  - `Host string`, `Port int` (padrão `587`), `Username string`, `Password string`, `Identity string`, `TLSConfig *tls.Config`, `UseTLS bool`, `DialTimeout time.Duration`.

### Funções e Métodos Principais

- **`(m Message) Validate() error`**: valida remetente, destinatários, assunto, corpo, cabeçalhos, anexos e bloqueia injeção de cabeçalho (`\r`/`\n`).
- **`(m Message) Clone() Message`**: retorna cópia profunda defensiva da mensagem.
- **`(m Message) AllRecipients() ([]string, error)`**: retorna todos os endereços de envelope (`To`, `CC`, `BCC`).
- **`BuildMIME(msg Message) ([]byte, error)`**: gera payload MIME válido (`text/plain`, `text/html`, `multipart/alternative` ou `multipart/mixed` com anexos em base64).
- **`NewMemoryMailer() *MemoryMailer`**: mailer thread-safe em memória com `Send`, `Messages()`, `Last()`, `Reset()` e `SetError(err)`.
- **`NewSMTPMailer(cfg SMTPConfig) (*SMTPMailer, error)`**: mailer SMTP sobre `net/smtp`, com `WithDialAndSend(fn)` para testes offline.
- **`NewTemplateRenderer() *TemplateRenderer`**: registro thread-safe com `Register(name, textTmpl, htmlTmpl)`, `Render(name, data)` e `RenderMessage(name, data, base)`.

### Erros Sentinela

- `ErrMissingFrom`: remetente ausente.
- `ErrMissingRecipients`: nenhum destinatário em `To`, `CC` ou `BCC`.
- `ErrMissingSubject`: assunto vazio.
- `ErrMissingBody`: `Text` e `HTML` vazios simultaneamente.
- `ErrHeaderInjection`: caractere `\r` ou `\n` detectado em cabeçalho, endereço, assunto ou anexo.
- `ErrInvalidAddress`: endereço de e-mail inválido segundo `net/mail.ParseAddress`.
- `ErrInvalidAttachment`: anexo sem `Filename`.
- `ErrInvalidHeader`: cabeçalho customizado com chave vazia.
- `ErrMissingSMTPHost`: `SMTPConfig.Host` vazio.
- `ErrTemplateNotFound`: template solicitado não registrado.

---

## Licença

Consulte o arquivo `LICENSE` na raiz do repositório (Licença MIT).

