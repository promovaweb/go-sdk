# `queue/store/supabase` — Backend Supabase Queues (`pgmq`) para `queue.Queue`

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/infra/queue/store/supabase.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/infra/queue/store/supabase)

O submódulo `queue/store/supabase` implementa a interface `queue.Queue` sobre **Supabase Queues (`pgmq`)** em dois modos complementares, usando **apenas a biblioteca padrão do Go** além de `github.com/promovaweb/go-sdk/infra/queue` (zero CGO e zero dependências externas):

- **Modo API (`NewAPIStore`)**: invoca as funções RPC do `pgmq` via **Supabase PostgREST API** (`POST /rest/v1/rpc/send`, `/read`, `/delete`, `/archive`) com headers `apikey`, `Authorization: Bearer ...` e `Content-Profile: pgmq_public` configurável.
- **Modo Postgres SQL (`NewSQLStore`)**: executa diretamente as funções SQL da extensão `pgmq` (`pgmq.create`, `pgmq.send`, `pgmq.read`, `pgmq.delete`, `pgmq.archive`) sobre qualquer `*sql.DB` (incluindo conexões abertas com `db/driver/supabase.OpenPostgres`), com `EnsureQueue(ctx)` e validação estrita de nome de fila (`[a-zA-Z0-9_]`) contra SQL injection.

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/queue/store/supabase
```

- **Módulo:** `github.com/promovaweb/go-sdk/infra/queue/store/supabase`
- **Versão mínima do Go:** `go 1.27`
- **Dependências:** `github.com/promovaweb/go-sdk/infra/queue` e biblioteca padrão do Go (zero CGO, zero dependências externas).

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

## Uso no Modo API (PostgREST RPC) com `queue.WorkerPool`

Antes de usar o Modo API, habilite **Expose Queues via PostgREST** no painel do Supabase (schema `pgmq_public`) e crie a fila desejada.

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
	sbqueue "github.com/promovaweb/go-sdk/infra/queue/store/supabase"
)

func main() {
	store, err := sbqueue.NewAPIStore(
		sbqueue.APIConfig{
			ProjectURL:      os.Getenv("SUPABASE_URL"),
			APIKey:          os.Getenv("SUPABASE_SERVICE_ROLE_KEY"),
			QueueName:       "emails_queue",
			DeadLetterQueue: "emails_queue_dlq",
		},
		sbqueue.WithVisibilityTimeout(30*time.Second),
		sbqueue.WithDefaultMaxAttempts(3),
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

## Uso no Modo Postgres SQL (`*sql.DB`)

Quando sua aplicação já possui conexão direta ao Postgres do Supabase (por exemplo, via `db/driver/supabase.OpenPostgres`), use `NewSQLStore` para operar diretamente sobre a extensão `pgmq`:

```go
package main

import (
	"context"
	"database/sql"
	"log"
	"time"

	"github.com/promovaweb/go-sdk/infra/queue"
	sbqueue "github.com/promovaweb/go-sdk/infra/queue/store/supabase"
)

func runSQLWorker(ctx context.Context, db *sql.DB) error {
	store, err := sbqueue.NewSQLStore(
		db,
		sbqueue.WithQueueName("orders_queue"),
		sbqueue.WithVisibilityTimeout(45*time.Second),
		sbqueue.WithDefaultMaxAttempts(3),
	)
	if err != nil {
		return err
	}

	// Cria a fila no pgmq (e a DLQ, se configurada) de forma segura.
	if err := store.EnsureQueue(ctx); err != nil {
		return err
	}

	pool := queue.NewWorkerPool(store, queue.WithConcurrency(2))
	if err := pool.Register("order.sync", func(ctx context.Context, job queue.Job) error {
		log.Printf("sincronizando pedido %s", job.ID)
		return nil
	}); err != nil {
		return err
	}

	return pool.Run(ctx)
}
```

---

## Referência da API

### Construtores e Configuração

- **`APIConfig`**
  - `ProjectURL string`: URL base do projeto Supabase, como `https://<ref>.supabase.co` (obrigatório).
  - `APIKey string`: chave enviada no header `apikey` (obrigatório; sempre redigida em erros).
  - `BearerToken string`: token enviado em `Authorization: Bearer ...` (opcional; assume `APIKey` se omitido; sempre redigido em erros).
  - `QueueName string`: nome da fila no `pgmq` (padrão `"jobs"`, validado com `[a-zA-Z0-9_]`).
  - `DeadLetterQueue string`: fila opcional para encaminhar jobs mortos; quando vazia, utiliza `archive` na fila principal.
  - `ContentProfile string`: schema PostgREST enviado em `Content-Profile` e `Accept-Profile` (padrão `"pgmq_public"`).
  - `VisibilityTimeout time.Duration`: tempo de visibilidade (`sleep_seconds`) usado no `Dequeue` (padrão `30s`).
  - `DefaultMaxAttempts int`: tentativas máximas padrão quando `job.MaxAttempts == 0` (padrão `3`).
  - `HTTPClient *http.Client`: cliente HTTP opcional (padrão com timeout de `30s`).
- **`NewAPIStore(cfg APIConfig, opts ...Option) (*APIStore, error)`**
  - Cria um backend HTTP/PostgREST implementando `queue.Queue`.
- **`NewSQLStore(db *sql.DB, opts ...Option) (*SQLStore, error)`**
  - Cria um backend SQL/Postgres implementando `queue.Queue` sobre a extensão `pgmq`.

### Opções Compartilhadas (`Option`)

- `WithQueueName(name string)`: define o nome da fila principal (`^[a-zA-Z0-9_]+$`).
- `WithDeadLetterQueue(name string)`: define uma fila dedicada para jobs esgotados (`^[a-zA-Z0-9_]+$`).
- `WithContentProfile(profile string)`: sobrescreve o header `Content-Profile` / `Accept-Profile` no `APIStore`.
- `WithVisibilityTimeout(d time.Duration)`: define o visibility timeout das mensagens reivindicadas em `Dequeue`.
- `WithDefaultMaxAttempts(n int)`: define o número padrão de tentativas máximas.
- `WithHTTPClient(c *http.Client)`: substitui o cliente HTTP do `APIStore`.
- `WithClock(fn func() time.Time)`: injeta relógio determinístico para testes offline.

### Métodos Principais

- `EnsureQueue(ctx) error` (`SQLStore`): executa `SELECT pgmq.create($1)` para a fila principal e para a DLQ configurada.
- `Enqueue(ctx, job) (queue.Job, error)`: valida o job, calcula `sleep_seconds` a partir de `RunAt - now` e publica via `send`.
- `Dequeue(ctx) (*queue.Job, error)`: lê 1 mensagem via `read`, armazena o `msg_id` em mapa `inflight` thread-safe e retorna `(nil, queue.ErrEmpty)` quando não há jobs prontos.
- `Ack(ctx, jobID) error`: confirma a mensagem via `delete` e remove o registro de `inflight` (retorna `queue.ErrJobNotFound` se inexistente).
- `Nack(ctx, jobID, retryAt, cause) error`:
  - Quando `Attempts >= MaxAttempts` (ou `queue.ErrUnknownHandler`), move para `DeadLetterQueue` (`send` + `delete`) ou arquiva (`archive`).
  - Caso contrário, reagenda com atraso (`send` com `sleep_seconds` + `delete` da mensagem anterior).
- `DeadLetters(ctx) ([]queue.Job, error)`: retorna os jobs arquivados ou encaminhados para a DLQ.
- `ValidateQueueName(name string) error`: valida que o nome contém apenas `[a-zA-Z0-9_]`.

### Erros

- `ErrInvalidConfig`: configuração obrigatória ausente ou inválida em `NewAPIStore`.
- `ErrInvalidQueueName`: nome de fila vazio ou fora do padrão `[a-zA-Z0-9_]`.
- `ErrNilDB`: `*sql.DB` nulo passado para `NewSQLStore`.
- `*APIError`: erro retornado pelo PostgREST (`StatusCode`, `Code`, `Message`, `Details`, `Hint`, `Endpoint`), com `APIKey` e `BearerToken` sempre substituídos por `[REDACTED]`.

---

## Licença

Licença MIT. Consulte o arquivo `LICENSE` na raiz do repositório.

