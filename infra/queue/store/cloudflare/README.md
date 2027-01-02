# `queue/store/cloudflare` — Backend Cloudflare Queues para `queue.Queue`

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/infra/queue/store/cloudflare.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/infra/queue/store/cloudflare)

O submódulo `queue/store/cloudflare` implementa a interface `queue.Queue` sobre a **Cloudflare Queues REST API** (Pull Consumer API: `/messages`, `/messages/batch`, `/messages/pull` e `/messages/ack`), utilizando **apenas a biblioteca padrão do Go** além de `github.com/promovaweb/go-sdk/infra/queue`.

Ele permite conectar o `queue.WorkerPool` diretamente a filas gerenciadas na Cloudflare sem SDKs proprietários, com suporte a agendamento com `delay_seconds`, controle de `lease_id` thread-safe, retry com atraso, encaminhamento para Dead-Letter Queue (DLQ) e redação automática do `APIToken` em qualquer erro retornado.

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/queue/store/cloudflare
```

- **Módulo:** `github.com/promovaweb/go-sdk/infra/queue/store/cloudflare`
- **Versão mínima do Go:** `go 1.27`
- **Dependências:** `github.com/promovaweb/go-sdk/infra/queue` e biblioteca padrão do Go (zero dependências externas).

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

## Configuração do Pull Consumer na Cloudflare

Antes de consumir mensagens via HTTP, habilite um **Pull Consumer** na sua fila da Cloudflare:

1. No painel da Cloudflare (ou via Wrangler), crie a fila principal (e opcionalmente uma fila dedicada de DLQ).
2. Configure um consumidor do tipo **HTTP Pull** na fila principal para liberar os endpoints `/messages/pull` e `/messages/ack`.
3. Gere um **API Token** com permissão de leitura e escrita em **Account > Queues**.
4. Obtenha o `AccountID` e o `QueueID` da fila (e o `DeadLetterQueueID`, se quiser encaminhar jobs esgotados para outra fila Cloudflare).

---

## Uso com `queue.WorkerPool`

```go
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/signal"
	"time"

	"github.com/promovaweb/go-sdk/infra/queue"
	cfqueue "github.com/promovaweb/go-sdk/infra/queue/store/cloudflare"
)

func main() {
	store, err := cfqueue.New(
		cfqueue.Config{
			AccountID:         os.Getenv("CF_ACCOUNT_ID"),
			QueueID:           os.Getenv("CF_QUEUE_ID"),
			DeadLetterQueueID: os.Getenv("CF_DLQ_ID"),
			APIToken:          os.Getenv("CF_API_TOKEN"),
			VisibilityTimeout: 30 * time.Second,
		},
		cfqueue.WithDefaultMaxAttempts(3),
	)
	if err != nil {
		log.Fatal(err)
	}

	pool := queue.NewWorkerPool(
		store,
		queue.WithConcurrency(4),
		queue.WithPollInterval(250*time.Millisecond),
		queue.WithBaseBackoff(2*time.Second),
		queue.WithOnComplete(func(job queue.Job) {
			fmt.Printf("job concluído: %s (%s)\n", job.ID, job.Type)
		}),
		queue.WithOnError(func(job queue.Job, err error) {
			log.Printf("erro no job %s: %v", job.ID, err)
		}),
	)

	if err := pool.Register("email.welcome", func(ctx context.Context, job queue.Job) error {
		fmt.Printf("enviando e-mail: %s\n", string(job.Payload))
		return nil
	}); err != nil {
		log.Fatal(err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	_, err = store.Enqueue(ctx, queue.Job{
		Type:        "email.welcome",
		TenantID:    "acme",
		Payload:     json.RawMessage(`{"to":"ana@acme.com"}`),
		MaxAttempts: 3,
	})
	if err != nil {
		log.Fatal(err)
	}

	if err := pool.Run(ctx); err != nil {
		log.Fatal(err)
	}
}
```

---

## Referência da API

### Configuração e Construtor

- **`Config`**
  - `AccountID string`: identificador da conta Cloudflare (obrigatório).
  - `QueueID string`: identificador da fila principal na Cloudflare (obrigatório).
  - `APIToken string`: token Bearer da Cloudflare (obrigatório; sempre redigido em erros).
  - `BaseURL string`: URL base da API (padrão `https://api.cloudflare.com/client/v4`).
  - `VisibilityTimeout time.Duration`: tempo de lease enviado em `visibility_timeout_ms` no pull (padrão `30s`).
  - `HTTPClient *http.Client`: cliente HTTP opcional (padrão com timeout de `30s`).
  - `DeadLetterQueueID string`: fila opcional para encaminhar jobs que esgotaram `MaxAttempts`.
  - `DefaultMaxAttempts int`: padrão aplicado quando `job.MaxAttempts == 0` (padrão `3`).
- **`New(cfg Config, opts ...Option) (*Store, error)`**
  - Valida `AccountID`, `QueueID` e `APIToken` e aplica as opções funcionais.

### Opções (`Option`)

- `WithHTTPClient(c *http.Client)`: substitui o `*http.Client` utilizado nas chamadas REST.
- `WithBaseURL(rawURL string)`: substitui a URL base da API (útil para testes com `httptest.NewServer`).
- `WithClock(fn func() time.Time)`: injeta relógio determinístico para cálculo de `delay_seconds`.
- `WithVisibilityTimeout(d time.Duration)`: define o timeout de visibilidade das mensagens puxadas.
- `WithDefaultMaxAttempts(n int)`: define o padrão de tentativas máximas dos jobs.

### Métodos de `Store`

- `Enqueue(ctx, job) (queue.Job, error)`: publica em `POST /accounts/{account_id}/queues/{queue_id}/messages` calculando `delay_seconds` quando `RunAt` está no futuro.
- `EnqueueBatch(ctx, jobs) ([]queue.Job, error)`: publica múltiplos jobs em `POST /accounts/{account_id}/queues/{queue_id}/messages/batch`.
- `Dequeue(ctx) (*queue.Job, error)`: consulta `POST /accounts/{account_id}/queues/{queue_id}/messages/pull`, registra o `lease_id` em memória de forma thread-safe e retorna `(nil, queue.ErrEmpty)` quando não há mensagens prontas.
- `Ack(ctx, jobID) error`: confirma o `lease_id` em `POST .../messages/ack` (`acks`) e remove o job do rastreamento em andamento.
- `Nack(ctx, jobID, retryAt, cause) error`:
  - Quando `Attempts >= MaxAttempts` (ou `queue.ErrUnknownHandler`), confirma na fila principal (`acks`), encaminha para `DeadLetterQueueID` se configurado e registra o job para `DeadLetters`.
  - Caso contrário, reagenda via `POST .../messages/ack` (`retries`) com `delay_seconds`.
- `DeadLetters(ctx) ([]queue.Job, error)`: retorna cópias defensivas dos jobs encaminhados à DLQ por esta instância.

### Erros

- `ErrInvalidConfig`: configuração obrigatória ausente em `New`.
- `*APIError`: erro retornado pela API REST da Cloudflare (`StatusCode`, `Code`, `Message`, `Endpoint`), com o valor de `APIToken` sempre substituído por `[REDACTED]`.

---


---

## Guia de Integração e Boas Práticas

O módulo `infra/queue/store/cloudflare` (`github.com/promovaweb/go-sdk/infra/queue/store/cloudflare`) segue os padrões do Promovaweb Go SDK para facilitar adoção incremental, testes offline e baixo acoplamento entre camadas.

### Operação em Produção

- **Propagação de contexto:** passe sempre um `context.Context` com timeout ou cancelamento explícito nas chamadas de I/O, rede ou subprocessos.
- **Isolamento de credenciais:** carregue tokens, chaves e DSNs de variáveis de ambiente ou cofre de segredos; nunca versione credenciais no repositório.
- **Validação na inicialização:** valide configurações e dependências logo no bootstrap da aplicação para falhar rápido antes de aceitar tráfego.
- **Observabilidade:** registre erros com `fmt.Errorf("...: %w", err)` preservando erros sentinela para checagens com `errors.Is` e `errors.As`.
- **Testes determinísticos:** execute `go vet ./...` e `go test -race ./...` em CI sem depender de serviços externos.

### Resumo de Símbolos Exportados (Extraído do Código)

- **Tipos e interfaces:** `APIError`, `Config`, `Option`, `Store`.
- **Opções `With*`:** `WithHTTPClient`, `WithBaseURL`, `WithClock`, `WithVisibilityTimeout`, `WithDefaultMaxAttempts`.
- **Construtores e funções:** `New`.
- **Métodos principais:** `Error`, `Enqueue`, `EnqueueBatch`, `Dequeue`, `Ack`, `Nack`, `DeadLetters`.
- **Erros sentinela:** `ErrInvalidConfig`.

### Checklist de Adoção

1. Adicione o módulo com `go get github.com/promovaweb/go-sdk/infra/queue/store/cloudflare`.
2. Defina limites de timeout e retry compatíveis com o SLA do serviço consumidor.
3. Confirme que não há migrations SQL pendentes para este módulo.
4. Cubra o caminho feliz e o tratamento de erros com testes offline usando `GOWORK=off go test -race ./...`.

### Comandos Úteis de Verificação

```bash
cd infra/queue/store/cloudflare && GOWORK=off go vet ./...
cd infra/queue/store/cloudflare && GOWORK=off go test -race -count=1 ./...
```

### Compatibilidade com Outros Módulos do SDK

- Integra-se naturalmente com `core/doctor` para verificações de saúde no startup.
- Pode ser combinado com `runtime/events` e `infra/notify` para alertas e auditoria de falhas operacionais.
- Mantém compatibilidade com execução isolada (`GOWORK=off`) e em workspace Go (`go.work`).

---

## Licença

Licença MIT. Consulte o arquivo `LICENSE` na raiz do repositório.

