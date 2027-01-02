# `mail/driver/mailersend` — Driver MailerSend para `mail.Mailer`

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/infra/mail/driver/mailersend.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/infra/mail/driver/mailersend)

O submódulo `mail/driver/mailersend` implementa a interface `mail.Mailer` sobre a **MailerSend Email REST API** (`POST /v1/email`), construído **exclusivamente com a biblioteca padrão do Go** além de `github.com/promovaweb/go-sdk/infra/mail`.

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/mail/driver/mailersend
```

- **Módulo:** `github.com/promovaweb/go-sdk/infra/mail/driver/mailersend`
- **Versão mínima do Go:** `go 1.27`
- **Dependências:** `github.com/promovaweb/go-sdk/infra/mail` e biblioteca padrão do Go.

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

## Exemplo Completo

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/promovaweb/go-sdk/infra/mail"
	"github.com/promovaweb/go-sdk/infra/mail/driver/mailersend"
)

func main() {
	mailer, err := mailersend.New(mailersend.Config{
		APIKey:      os.Getenv("MAILERSEND_API_KEY"),
		DefaultFrom: "Acme <noreply@acme.com>",
	})
	if err != nil {
		log.Fatal(err)
	}

	res, err := mailer.Send(context.Background(), mail.Message{
		To:      []string{"Ana <ana@acme.com>"},
		ReplyTo: "Suporte <suporte@acme.com>",
		Subject: "Bem-vinda à Acme",
		Text:    "Olá Ana, sua conta está ativa.",
		HTML:    "<p>Olá <strong>Ana</strong>, sua conta está ativa.</p>",
		Headers: map[string]string{
			"X-Entity-Ref-ID":     "user-42",
			mailersend.TagsHeader: "boas-vindas, onboarding",
		},
		Attachments: []mail.Attachment{
			{
				Filename:    "boas-vindas.txt",
				ContentType: "text/plain",
				Content:     []byte("Bem-vinda à Acme!"),
			},
		},
	})
	if err != nil {
		var apiErr *mailersend.APIError
		if errors.As(err, &apiErr) {
			log.Fatalf("MailerSend API (%d): %s", apiErr.StatusCode, apiErr.Message)
		}
		log.Fatal(err)
	}

	fmt.Println("Message-ID:", res.MessageID)
	fmt.Println("Aceito em:", res.AcceptedAt)
}
```

---

## Referência da API

### Tipos Exportados

- **`Config`**
  - `APIKey string`: token da API MailerSend usado no cabeçalho `Authorization: Bearer` (obrigatório e redigido automaticamente em erros).
  - `BaseURL string`: URL base opcional da API (padrão `https://api.mailersend.com`).
  - `DefaultFrom string`: remetente padrão opcional aplicado quando `msg.From` está vazio.
  - `HTTPClient *http.Client`: cliente HTTP opcional (padrão com timeout de 30s).
- **`Mailer`**
  - Implementa `mail.Mailer` e é seguro para uso concorrente entre goroutines.
  - `Send(ctx context.Context, msg mail.Message) (mail.Result, error)`: aplica `DefaultFrom` quando necessário, valida `msg.Validate()`, envia `POST /v1/email` com anexos em base64 e captura o cabeçalho `X-Message-Id` da resposta `202 Accepted`.
- **`Option`**
  - `WithBaseURL(baseURL string)`: sobrescreve a URL base da API.
  - `WithDefaultFrom(from string)`: define o remetente padrão opcional.
  - `WithHTTPClient(client *http.Client)`: define um `*http.Client` customizado.
  - `WithClock(now func() time.Time)`: injeta relógio customizado para `Result.AcceptedAt`.
- **`APIError`**
  - `StatusCode int`: código HTTP retornado pela API.
  - `Message string`: mensagem de erro retornada pela API com a `APIKey` redigida.
  - `Body string`: corpo bruto da resposta com a `APIKey` redigida.

### Tags e Cabeçalhos Customizados

- Cabeçalhos em `msg.Headers` são serializados no array `headers` (`[{"name": "...", "value": "..."}]`).
- O cabeçalho opcional `X-MailerSend-Tags` (`mailersend.TagsHeader`) é convertido para o campo JSON `tags` (lista separada por vírgulas) e removido de `headers`.

### Erros Sentinela

- `ErrMissingAPIKey`: `Config.APIKey` vazio.
- `ErrInvalidBaseURL`: `BaseURL` malformada ou sem esquema `http`/`https`.
- `ErrInvalidDefaultFrom`: `Config.DefaultFrom` inválido segundo RFC 5322 ou com `\r`/`\n`.

---

## Arquitetura e Segurança

- **Isolamento de `go.mod`:** `infra/mail/driver/mailersend` possui dependências isoladas para que o módulo principal permaneça enxuto.
- **Credenciais e transporte:** segredos e tokens devem ser fornecidos via variáveis de ambiente ou `core/vault`, nunca versionados em código.
- **Erros e timeouts:** chamadas externas respeitam `context.Context` e clientes HTTP injetáveis para timeouts previsíveis e testes offline com `httptest.NewServer`.
- **Conformidade de contrato:** Driver MailerSend HTTP para `infra/mail`, intercambiável com implementações em memória nos testes unitários.

---

## Símbolos Exportados (Extraídos do Código)

- `type Config struct`
- `type Option func(*Mailer)`
- `func WithBaseURL(baseURL string) Option`
- `func WithDefaultFrom(from string) Option`
- `func WithHTTPClient(client *http.Client) Option`
- `func WithClock(now func() time.Time) Option`
- `type APIError struct`
- `func (e *APIError) Error() string`
- `type Mailer struct`
- `func New(cfg Config, opts ...Option) (*Mailer, error)`
- `func (m *Mailer) Send(ctx context.Context, msg mail.Message) (mail.Result, error)`

---

## Migrations SQL

Este submódulo não possui `Migrations() fs.FS`.

---

## Testes Offline

```bash
cd infra/mail/driver/mailersend && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

---

## Licença

Distribuído sob a licença MIT. Consulte o arquivo `LICENSE` na raiz do repositório.
