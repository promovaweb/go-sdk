# `mail/driver/ses` — Driver AWS SES v2 para `mail.Mailer`

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/infra/mail/driver/ses.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/infra/mail/driver/ses)

O submódulo `mail/driver/ses` implementa a interface `mail.Mailer` sobre a **AWS SES v2 API** (`POST /v2/email/outbound-emails`) com assinatura **AWS Signature Version 4 (SigV4)** construída **exclusivamente com a biblioteca padrão do Go** (`crypto/hmac`, `crypto/sha256`), além de `github.com/promovaweb/go-sdk/infra/mail`.

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/mail/driver/ses
```

- **Módulo:** `github.com/promovaweb/go-sdk/infra/mail/driver/ses`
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
	"github.com/promovaweb/go-sdk/infra/mail/driver/ses"
)

func main() {
	mailer, err := ses.New(ses.Config{
		Region:               "us-east-1",
		AccessKeyID:          os.Getenv("AWS_ACCESS_KEY_ID"),
		SecretAccessKey:      os.Getenv("AWS_SECRET_ACCESS_KEY"),
		SessionToken:         os.Getenv("AWS_SESSION_TOKEN"),
		ConfigurationSetName: "transacional",
		DefaultFrom:          "Acme <noreply@acme.com>",
	})
	if err != nil {
		log.Fatal(err)
	}

	res, err := mailer.Send(context.Background(), mail.Message{
		To:      []string{"Ana <ana@acme.com>"},
		ReplyTo: "suporte@acme.com",
		Subject: "Bem-vinda à Acme",
		Text:    "Olá Ana, sua conta está ativa.",
		HTML:    "<p>Olá <strong>Ana</strong>, sua conta está ativa.</p>",
		Attachments: []mail.Attachment{
			{
				Filename:    "boas-vindas.txt",
				ContentType: "text/plain",
				Content:     []byte("Bem-vinda à Acme!"),
			},
		},
	})
	if err != nil {
		var apiErr *ses.APIError
		if errors.As(err, &apiErr) {
			log.Fatalf("SES API (%d, %s): %s", apiErr.StatusCode, apiErr.Code, apiErr.Message)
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
  - `Region string`: região AWS obrigatória (ex.: `us-east-1`, `sa-east-1`).
  - `AccessKeyID string`: chave de acesso AWS usada na assinatura SigV4 (obrigatória e redigida em erros).
  - `SecretAccessKey string`: chave secreta AWS usada na assinatura SigV4 (obrigatória e redigida em erros).
  - `SessionToken string`: token STS opcional enviado em `X-Amz-Security-Token` (redigido em erros).
  - `Endpoint string`: endpoint opcional (padrão `https://email.<region>.amazonaws.com`).
  - `ConfigurationSetName string`: conjunto de configuração SES opcional.
  - `DefaultFrom string`: remetente padrão opcional usado quando `mail.Message.From` está vazio.
  - `HTTPClient *http.Client`: cliente HTTP opcional (padrão com timeout de 30s).
- **`Mailer`**
  - Implementa `mail.Mailer` e é seguro para uso concorrente entre goroutines.
  - `Send(ctx context.Context, msg mail.Message) (mail.Result, error)`: valida `msg.Validate()`, usa `Content.Raw` (via `mail.BuildMIME` em base64) quando há anexos ou cabeçalhos customizados e `Content.Simple` nos demais casos.
- **`Option`**
  - `WithEndpoint(endpoint string)`: sobrescreve a URL do endpoint SES v2.
  - `WithHTTPClient(client *http.Client)`: define um `*http.Client` customizado.
  - `WithConfigurationSetName(name string)`: define o `ConfigurationSetName` padrão.
  - `WithDefaultFrom(from string)`: define o remetente padrão.
  - `WithClock(now func() time.Time)`: injeta relógio customizado para assinatura SigV4 e `Result.AcceptedAt`.
- **`APIError`**
  - `StatusCode int`: código HTTP retornado pela API.
  - `Code string`: código de erro retornado por `X-Amzn-Errortype` ou corpo JSON.
  - `Message string`: mensagem de erro com credenciais redigidas.
  - `RequestID string`: identificador da requisição (`X-Amzn-Requestid`).
  - `Body string`: corpo bruto da resposta com credenciais redigidas.

### Erros Sentinela

- `ErrMissingRegion`: `Config.Region` vazio.
- `ErrMissingAccessKeyID`: `Config.AccessKeyID` vazio.
- `ErrMissingSecretAccessKey`: `Config.SecretAccessKey` vazio.
- `ErrInvalidEndpoint`: `Endpoint` malformado ou sem esquema `http`/`https`.

---

## Arquitetura e Segurança

- **Isolamento de `go.mod`:** `infra/mail/driver/ses` possui dependências isoladas para que o módulo principal permaneça enxuto.
- **Credenciais e transporte:** segredos e tokens devem ser fornecidos via variáveis de ambiente ou `core/vault`, nunca versionados em código.
- **Erros e timeouts:** chamadas externas respeitam `context.Context` e clientes HTTP injetáveis para timeouts previsíveis e testes offline com `httptest.NewServer`.
- **Conformidade de contrato:** Driver AWS SES v2 para `infra/mail`, intercambiável com implementações em memória nos testes unitários.

---

## Símbolos Exportados (Extraídos do Código)

- `type Config struct`
- `type Option func(*Mailer)`
- `func WithEndpoint(endpoint string) Option`
- `func WithHTTPClient(client *http.Client) Option`
- `func WithConfigurationSetName(name string) Option`
- `func WithDefaultFrom(from string) Option`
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
cd infra/mail/driver/ses && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

---


---

## Guia de Integração e Boas Práticas

O módulo `infra/mail/driver/ses` (`github.com/promovaweb/go-sdk/infra/mail/driver/ses`) segue os padrões do Promovaweb Go SDK para facilitar adoção incremental, testes offline e baixo acoplamento entre camadas.

### Operação em Produção

- **Propagação de contexto:** passe sempre um `context.Context` com timeout ou cancelamento explícito nas chamadas de I/O, rede ou subprocessos.
- **Isolamento de credenciais:** carregue tokens, chaves e DSNs de variáveis de ambiente ou cofre de segredos; nunca versione credenciais no repositório.
- **Validação na inicialização:** valide configurações e dependências logo no bootstrap da aplicação para falhar rápido antes de aceitar tráfego.
- **Observabilidade:** registre erros com `fmt.Errorf("...: %w", err)` preservando erros sentinela para checagens com `errors.Is` e `errors.As`.
- **Testes determinísticos:** execute `go vet ./...` e `go test -race ./...` em CI sem depender de serviços externos.

### Resumo de Símbolos Exportados (Extraído do Código)

- **Tipos e interfaces:** `Config`, `Option`, `APIError`, `Mailer`.
- **Opções `With*`:** `WithEndpoint`, `WithHTTPClient`, `WithConfigurationSetName`, `WithDefaultFrom`, `WithClock`.
- **Construtores e funções:** `New`.
- **Métodos principais:** `Error`, `Send`.

### Checklist de Adoção

1. Adicione o módulo com `go get github.com/promovaweb/go-sdk/infra/mail/driver/ses`.
2. Defina limites de timeout e retry compatíveis com o SLA do serviço consumidor.
3. Confirme que não há migrations SQL pendentes para este módulo.
4. Cubra o caminho feliz e o tratamento de erros com testes offline usando `GOWORK=off go test -race ./...`.

### Comandos Úteis de Verificação

```bash
cd infra/mail/driver/ses && GOWORK=off go vet ./...
cd infra/mail/driver/ses && GOWORK=off go test -race -count=1 ./...
```

### Compatibilidade com Outros Módulos do SDK

- Integra-se naturalmente com `core/doctor` para verificações de saúde no startup.
- Pode ser combinado com `runtime/events` e `infra/notify` para alertas e auditoria de falhas operacionais.
- Mantém compatibilidade com execução isolada (`GOWORK=off`) e em workspace Go (`go.work`).

---

## Licença

Distribuído sob a licença MIT. Consulte o arquivo `LICENSE` na raiz do repositório.
