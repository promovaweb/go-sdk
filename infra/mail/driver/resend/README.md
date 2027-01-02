# `mail/driver/resend` — Driver Resend para `mail.Mailer`

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/infra/mail/driver/resend.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/infra/mail/driver/resend)

O submódulo `mail/driver/resend` implementa a interface `mail.Mailer` sobre a **Resend Emails REST API** (`POST /emails`), construído **exclusivamente com a biblioteca padrão do Go** além de `github.com/promovaweb/go-sdk/infra/mail`.

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/mail/driver/resend
```

- **Módulo:** `github.com/promovaweb/go-sdk/infra/mail/driver/resend`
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
	"github.com/promovaweb/go-sdk/infra/mail/driver/resend"
)

func main() {
	mailer, err := resend.New(
		resend.Config{
			APIKey: os.Getenv("RESEND_API_KEY"),
		},
		resend.WithIdempotencyKey("welcome-ana-001"),
	)
	if err != nil {
		log.Fatal(err)
	}

	res, err := mailer.Send(context.Background(), mail.Message{
		From:    "Acme <noreply@acme.com>",
		To:      []string{"Ana <ana@acme.com>"},
		ReplyTo: "suporte@acme.com",
		Subject: "Bem-vinda à Acme",
		Text:    "Olá Ana, sua conta está ativa.",
		HTML:    "<p>Olá <strong>Ana</strong>, sua conta está ativa.</p>",
		Headers: map[string]string{
			"X-Entity-Ref-ID": "user-42",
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
		var apiErr *resend.APIError
		if errors.As(err, &apiErr) {
			log.Fatalf("Resend API (%d): %s", apiErr.StatusCode, apiErr.Message)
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
  - `APIKey string`: chave da API Resend usada no cabeçalho `Authorization: Bearer` (obrigatória e redigida automaticamente em erros).
  - `BaseURL string`: URL base opcional da API (padrão `https://api.resend.com`).
  - `HTTPClient *http.Client`: cliente HTTP opcional (padrão com timeout de 30s).
- **`Mailer`**
  - Implementa `mail.Mailer` e é seguro para uso concorrente entre goroutines.
  - `Send(ctx context.Context, msg mail.Message) (mail.Result, error)`: valida `msg.Validate()`, envia `POST /emails` com anexos em base64 e retorna `mail.Result{MessageID, AcceptedAt}`.
- **`Option`**
  - `WithBaseURL(baseURL string)`: sobrescreve a URL base da API.
  - `WithHTTPClient(client *http.Client)`: define um `*http.Client` customizado.
  - `WithIdempotencyKey(key string)`: define o cabeçalho `Idempotency-Key` padrão para requisições.
  - `WithClock(now func() time.Time)`: injeta relógio customizado para `Result.AcceptedAt`.
- **`APIError`**
  - `StatusCode int`: código HTTP retornado pela API.
  - `Name string`: nome do erro retornado pela API, quando disponível.
  - `Message string`: mensagem de erro com a `APIKey` redigida.
  - `Body string`: corpo bruto da resposta com a `APIKey` redigida.

### Funções Auxiliares

- **`New(cfg Config, opts ...Option) (*Mailer, error)`**: cria e valida uma nova instância de `*Mailer`.
- **`ContextWithIdempotencyKey(ctx context.Context, key string) context.Context`**: define `Idempotency-Key` apenas para uma chamada `Send` específica.

### Precedência de `Idempotency-Key`

1. Cabeçalho `Idempotency-Key` em `msg.Headers` (removido do payload JSON `headers` e enviado como cabeçalho HTTP).
2. Valor definido via `ContextWithIdempotencyKey(ctx, key)`.
3. Valor padrão configurado via `WithIdempotencyKey(key)`.

### Erros Sentinela

- `ErrMissingAPIKey`: `Config.APIKey` vazio.
- `ErrInvalidBaseURL`: `BaseURL` malformada ou sem esquema `http`/`https`.

---

## Arquitetura e Segurança

- **Isolamento de `go.mod`:** `infra/mail/driver/resend` possui dependências isoladas para que o módulo principal permaneça enxuto.
- **Credenciais e transporte:** segredos e tokens devem ser fornecidos via variáveis de ambiente ou `core/vault`, nunca versionados em código.
- **Erros e timeouts:** chamadas externas respeitam `context.Context` e clientes HTTP injetáveis para timeouts previsíveis e testes offline com `httptest.NewServer`.
- **Conformidade de contrato:** Driver Resend HTTP para `infra/mail`, intercambiável com implementações em memória nos testes unitários.

---

## Símbolos Exportados (Extraídos do Código)

- `type Config struct`
- `type Option func(*Mailer)`
- `func WithBaseURL(baseURL string) Option`
- `func WithHTTPClient(client *http.Client) Option`
- `func WithIdempotencyKey(key string) Option`
- `func WithClock(now func() time.Time) Option`
- `func ContextWithIdempotencyKey(ctx context.Context, key string) context.Context`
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
cd infra/mail/driver/resend && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

---

## Licença

Distribuído sob a licença MIT. Consulte o arquivo `LICENSE` na raiz do repositório.
