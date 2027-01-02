# `queue` — Fila de Jobs em Background, Dead-Letter e WorkerPool

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/queue.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/infra/queue)

O pacote `queue` fornece uma fila de jobs em background com agendamento futuro, rastreamento de execuções em andamento, dead-letter queue e um pool de workers com backoff exponencial, recuperação de panic e shutdown gracioso, escrito **exclusivamente com a biblioteca padrão do Go** (zero dependências externas).

Ele resolve o processamento assíncrono em APIs, CLIs e serviços multi-tenant sem acoplar o domínio a brokers externos, permitindo desenvolver e testar fluxos completos em memória com `MemoryQueue` e trocar a implementação da interface `Queue` quando necessário.

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/queue
```

- **Módulo:** `github.com/promovaweb/go-sdk/infra/queue`
- **Versão mínima do Go:** `go 1.27`
- **Dependências externas:** nenhuma (apenas biblioteca padrão do Go).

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
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/promovaweb/go-sdk/infra/queue"
)

func main() {
	q := queue.NewMemoryQueue()

	pool := queue.NewWorkerPool(
		q,
		queue.WithConcurrency(4),
		queue.WithPollInterval(25*time.Millisecond),
		queue.WithBaseBackoff(100*time.Millisecond),
		queue.WithOnComplete(func(job queue.Job) {
			fmt.Printf("job concluído: %s (%s)\n", job.ID, job.Type)
		}),
		queue.WithOnError(func(job queue.Job, err error) {
			log.Printf("erro no job %s (tentativa %d): %v", job.ID, job.Attempts, err)
		}),
	)

	if err := pool.Register("email.welcome", func(ctx context.Context, job queue.Job) error {
		fmt.Printf("processando payload: %s\n", string(job.Payload))
		return nil
	}); err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	_, err := q.Enqueue(ctx, queue.Job{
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

## Exemplo com Delay, Retry e Dead-Letter em Testes Offline

```go
package jobs_test

import (
	"errors"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/infra/queue"
)

func TestDelayedRetryAndDeadLetter(t *testing.T) {
	now := time.Date(2027, 1, 1, 10, 0, 0, 0, time.UTC)
	q := queue.NewMemoryQueue(queue.WithClock(func() time.Time { return now }))

	job, err := q.Enqueue(t.Context(), queue.Job{
		ID:          "job_invoice_1",
		Type:        "invoice.sync",
		MaxAttempts: 2,
		RunAt:       now.Add(30 * time.Second),
	})
	if err != nil {
		t.Fatal(err)
	}

	// Antes de RunAt, nenhum job está pronto.
	if _, err := q.Dequeue(t.Context()); !errors.Is(err, queue.ErrEmpty) {
		t.Fatalf("esperava ErrEmpty, obteve %v", err)
	}

	// Avança o relógio para liberar a tentativa 1.
	now = now.Add(30 * time.Second)
	claimed, err := q.Dequeue(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	// Falha na tentativa 1 reagenda para o futuro.
	if err := q.Nack(t.Context(), claimed.ID, now.Add(10*time.Second), errors.New("timeout")); err != nil {
		t.Fatal(err)
	}

	// Avança o relógio para a tentativa 2 e falha novamente -> dead-letter.
	now = now.Add(10 * time.Second)
	if _, err := q.Dequeue(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := q.Nack(t.Context(), job.ID, now, errors.New("rejeitado")); err != nil {
		t.Fatal(err)
	}

	dls, err := q.DeadLetters(t.Context())
	if err != nil || len(dls) != 1 {
		t.Fatalf("esperava 1 dead-letter, obteve %d (err=%v)", len(dls), err)
	}
}
```

---

## Referência da API

### Tipos Exportados

- **`Job`**
  - Campos: `ID`, `Type`, `TenantID`, `Payload json.RawMessage`, `Attempts`, `MaxAttempts`, `RunAt time.Time`, `CreatedAt time.Time`, `LastError`, `Metadata map[string]string`.
  - `(j Job) Validate() error`: exige `Type` não vazio e contadores não negativos.
  - `(j Job) Clone() Job`: retorna cópia defensiva isolando `Payload` e `Metadata`.
- **`Queue` (interface)**
  - `Enqueue(ctx context.Context, job Job) (Job, error)`: agenda um job e retorna a cópia armazenada com defaults aplicados.
  - `Dequeue(ctx context.Context) (*Job, error)`: reivindica o próximo job pronto ou retorna `(nil, ErrEmpty)`.
  - `Ack(ctx context.Context, jobID string) error`: confirma a conclusão de um job em andamento.
  - `Nack(ctx context.Context, jobID string, retryAt time.Time, cause error) error`: reagenda o job ou move para a dead-letter queue ao atingir `MaxAttempts`.
  - `DeadLetters(ctx context.Context) ([]Job, error)`: retorna cópias defensivas dos jobs na dead-letter queue.
- **`HandlerFunc`**
  - Assinatura: `func(ctx context.Context, job Job) error`.

### Implementação em Memória (`MemoryQueue`)

- **`NewMemoryQueue(opts ...QueueOption) *MemoryQueue`**: cria uma fila em memória thread-safe com rastreamento de in-flight, agendamento futuro e dead-letter queue.
- **Opções (`QueueOption`)**:
  - `WithClock(fn func() time.Time)`: injeta relógio determinístico para testes offline.
  - `WithDefaultMaxAttempts(n int)`: define o padrão de `MaxAttempts` quando `job.MaxAttempts == 0` (padrão `3`).
- **Inspeção auxiliar**:
  - `Pending() int`: quantidade de jobs aguardando execução.
  - `InFlight() int`: quantidade de jobs atualmente em execução.

### Pool de Workers (`WorkerPool`)

- **`NewWorkerPool(q Queue, opts ...WorkerOption) *WorkerPool`**: cria um pool de workers associado à fila `q`.
- **Opções (`WorkerOption`)**:
  - `WithConcurrency(n int)`: número de goroutines consumidoras em paralelo (padrão `1`).
  - `WithPollInterval(d time.Duration)`: intervalo entre consultas quando a fila retorna `ErrEmpty` (padrão `50ms`).
  - `WithBaseBackoff(d time.Duration)`: atraso inicial do backoff exponencial em falhas (padrão `100ms`).
  - `WithOnError(fn func(Job, error))`: callback chamado em falhas, panics ou handler desconhecido.
  - `WithOnComplete(fn func(Job))`: callback chamado após `Ack` bem-sucedido.
- **Métodos**:
  - `Register(jobType string, h HandlerFunc) error`: associa um handler a um tipo de job; rejeita tipo vazio, handler `nil` ou duplicado.
  - `Run(ctx context.Context) error`: inicia os workers e bloqueia até o cancelamento de `ctx`, aguardando o término e o `Ack`/`Nack` de todos os jobs em andamento.

### Erros Sentinela

- `ErrEmpty`: nenhum job pronto para execução em `Dequeue`.
- `ErrJobNotFound`: `jobID` não encontrado entre os jobs em andamento em `Ack` ou `Nack`.
- `ErrInvalidJob`: job inválido em `Validate()` ou `Enqueue()`.
- `ErrInvalidHandler`: tipo de job vazio ou `HandlerFunc` nulo em `Register()`.
- `ErrDuplicateHandler`: tentativa de registrar um tipo de job já cadastrado.
- `ErrUnknownHandler`: job consumido pelo `WorkerPool` sem handler registrado (enviado à dead-letter queue).
- `ErrNilQueue`: `WorkerPool.Run` chamado com fila `nil`.

---

## Licença

Licença MIT. Consulte o arquivo `LICENSE` na raiz do repositório.

