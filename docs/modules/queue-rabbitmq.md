# Módulo `queue/store/rabbitmq`

O submódulo `github.com/promovaweb/go-sdk/infra/queue/store/rabbitmq` fornece uma implementação persistente de `queue.Queue` sobre **RabbitMQ (AMQP 0-9-1)**, com topologia gerenciada de exchange, fila principal, fila de retry baseada em TTL e dead-letter queue (DLQ).

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/queue/store/rabbitmq
```

- **Import path:** `github.com/promovaweb/go-sdk/infra/queue/store/rabbitmq`
- **Go:** `1.27+`
- **Dependências diretas:** `github.com/promovaweb/go-sdk/infra/queue`, `github.com/rabbitmq/amqp091-go`

---

## Arquitetura e Topologia AMQP

O pacote mantém uma topologia enxuta usando uma única exchange `direct` durável e três filas duráveis vinculadas a ela:

1. **Exchange principal** (`DefaultExchange = "gosdk.jobs"`, tipo `direct`, durável): centraliza o roteamento por routing key.
2. **Fila principal** (`DefaultQueueName = "gosdk.jobs.main"`):
   - Vinculada à exchange com routing key igual ao nome da fila.
   - Declarada com `x-dead-letter-exchange` = exchange principal e `x-dead-letter-routing-key` = nome da DLQ, garantindo que mensagens rejeitadas sem requeue (como JSON corrompido) sejam preservadas na DLQ.
3. **Fila de retry** (`DefaultRetryQueue = "gosdk.jobs.retry"`):
   - Vinculada à exchange com routing key igual ao nome da fila de retry.
   - Declarada com `x-dead-letter-exchange` = exchange principal e `x-dead-letter-routing-key` = nome da fila principal.
   - Jobs agendados com `RunAt > now` ou reagendados via `Nack` são publicados nessa fila com o campo `Expiration` (TTL por mensagem em milissegundos). Quando o TTL vence, o RabbitMQ dead-lettera a mensagem de volta para a fila principal.
4. **Dead-Letter Queue** (`DefaultDeadLetterQueue = "gosdk.jobs.dlq"`):
   - Vinculada à exchange com routing key igual ao nome da DLQ.
   - Recebe jobs que esgotaram `MaxAttempts` ou falharam com `queue.ErrUnknownHandler`.

---

## Semântica de Entrega e Concorrência

- **Persistência:** todas as mensagens são serializadas em JSON e publicadas com `ContentType: "application/json"` e `DeliveryMode: amqp091.Persistent`.
- **Thread-safety no canal AMQP:** como `*amqp091.Channel` não é seguro para acesso concorrente sem sincronização, o `Store` serializa as chamadas ao canal sob mutex interno, permitindo usar o mesmo `*Store` com `queue.WorkerPool` e `queue.WithConcurrency(N)`.
- **Garantia at-least-once no `Nack`:** ao falhar um job, o `Store` primeiro publica o job atualizado (com `LastError`, `Attempts` e `RunAt`/`Expiration`) na fila de retry ou na DLQ, e somente após a publicação bem-sucedida confirma (`Ack`) a entrega original no broker.
- **Inspeção segura em `DeadLetters`:** as mensagens da DLQ são lidas com `Get(dlq, autoAck=false)` e devolvidas imediatamente via `Nack(tag, false, true)` em ordem reversa, preservando a fila intacta e sem usar `multiple=true` (evitando afetar jobs em andamento na fila principal).

---

## Exemplo Completo com `rabbitmq.Dial` e `queue.WorkerPool`

```go
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os/signal"
	"syscall"
	"time"

	"github.com/promovaweb/go-sdk/infra/queue"
	"github.com/promovaweb/go-sdk/infra/queue/store/rabbitmq"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	store, closeStore, err := rabbitmq.Dial(
		"amqp://guest:guest@localhost:5672/",
		rabbitmq.WithExchange("billing.jobs"),
		rabbitmq.WithQueueName("billing.jobs.main"),
		rabbitmq.WithRetryQueue("billing.jobs.retry"),
		rabbitmq.WithDeadLetterQueue("billing.jobs.dlq"),
		rabbitmq.WithDefaultMaxAttempts(3),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = closeStore() }()

	if err := store.EnsureTopology(ctx); err != nil {
		log.Fatal(err)
	}

	pool := queue.NewWorkerPool(
		store,
		queue.WithConcurrency(4),
		queue.WithPollInterval(50*time.Millisecond),
		queue.WithBaseBackoff(500*time.Millisecond),
	)

	if err := pool.Register("invoice.charge", func(ctx context.Context, job queue.Job) error {
		fmt.Printf("cobrando fatura: %s (tentativa %d)\n", string(job.Payload), job.Attempts)
		return nil
	}); err != nil {
		log.Fatal(err)
	}

	_, err = store.Enqueue(ctx, queue.Job{
		Type:     "invoice.charge",
		TenantID: "acme",
		Payload:  json.RawMessage(`{"invoice_id":"inv_123"}`),
		RunAt:    time.Now().Add(5 * time.Second),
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

## Testes Offline com a Interface `Channel`

O `Store` depende apenas da interface `rabbitmq.Channel`, permitindo injetar um canal em memória nos testes unitários sem subir um servidor RabbitMQ:

- Use `rabbitmq.New(fakeCh, rabbitmq.WithClock(clock))` para testar agendamento futuro, cálculo de `Expiration`, retries, envio para DLQ e integração com `queue.WorkerPool` de forma 100% determinística e compatível com `go test -race`.
- Em produção, use `rabbitmq.Dial(url, opts...)` ou encapsule um canal já existente com `rabbitmq.NewAMQPChannel(ch)`.

---

## Referência da API

### Construtores e Adaptadores

- `Dial(url string, opts ...Option) (*Store, func() error, error)`: conecta ao broker, abre canal, cria o `Store` e retorna função de fechamento idempotente.
- `New(ch Channel, opts ...Option) (*Store, error)`: cria o `Store` sobre qualquer implementação de `Channel`.
- `NewAMQPChannel(ch *amqp091.Channel) Channel`: adapta `*amqp091.Channel` para `Channel`.

### Opções (`Option`)

- `WithExchange(name string)`: nome da exchange direct (padrão `gosdk.jobs`).
- `WithQueueName(name string)`: nome da fila principal (padrão `gosdk.jobs.main`).
- `WithDeadLetterQueue(name string)`: nome da DLQ (padrão `gosdk.jobs.dlq`).
- `WithRetryQueue(name string)`: nome da fila de retry (padrão `gosdk.jobs.retry`).
- `WithClock(fn func() time.Time)`: função de relógio para timestamps e cálculo de TTL.
- `WithDefaultMaxAttempts(n int)`: padrão de `MaxAttempts` quando o job é enfileirado com `0` (padrão `3`).

### Métodos do `Store`

- `EnsureTopology(ctx context.Context) error`: declara exchange, filas e bindings.
- `Enqueue(ctx context.Context, job queue.Job) (queue.Job, error)`: enfileira imediato ou agendado.
- `Dequeue(ctx context.Context) (*queue.Job, error)`: reivindica o próximo job pronto ou retorna `(nil, queue.ErrEmpty)`.
- `Ack(ctx context.Context, jobID string) error`: confirma a entrega e remove de `inflight`.
- `Nack(ctx context.Context, jobID string, retryAt time.Time, cause error) error`: reagenda na fila de retry ou envia à DLQ.
- `DeadLetters(ctx context.Context) ([]queue.Job, error)`: lista os jobs da DLQ sem removê-los.
- `InFlight() int`: quantidade de jobs atualmente em execução.

### Erros Sentinela

- `ErrNilChannel`: canal nulo informado em `New`.
- `ErrEmptyURL`: URL vazia informada em `Dial`.
- Erros propagados de `queue`: `queue.ErrEmpty`, `queue.ErrJobNotFound`, `queue.ErrInvalidJob`, `queue.ErrUnknownHandler`.
