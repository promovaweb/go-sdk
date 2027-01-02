# Usar `queue`

O módulo `github.com/promovaweb/go-sdk/infra/queue` oferece uma fila de jobs em
background com agendamento futuro, dead-letter queue e pool de workers usando
apenas a biblioteca padrão do Go (stdlib pura).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/queue
```

## Modelo de dados e contrato

- `queue.Job`: `ID`, `Type`, `TenantID`, `Payload json.RawMessage`, `Attempts`, `MaxAttempts`, `RunAt`, `CreatedAt`, `LastError`, `Metadata map[string]string`.
- `Job.Validate()` exige `Type` não vazio e contadores não negativos. `Job.Clone()` isola `Payload` e `Metadata`.
- `queue.Queue`: interface com `Enqueue`, `Dequeue`, `Ack`, `Nack` e `DeadLetters`.
- `queue.HandlerFunc`: `func(ctx context.Context, job Job) error`.

## Fila em memória (`MemoryQueue`)

- `queue.NewMemoryQueue(opts...)`: fila thread-safe em memória com rastreamento de in-flight, agendamento por `RunAt` e dead-letter queue.
- Opções: `WithClock(fn func() time.Time)` e `WithDefaultMaxAttempts(n int)` (padrão `3`).
- `Dequeue` retorna `(nil, ErrEmpty)` quando não há job pronto (`RunAt <= now`).
- `Nack` grava `LastError` e reagenda para `retryAt`, ou move para dead-letter quando `Attempts >= MaxAttempts` ou quando `cause` envolve `ErrUnknownHandler`.

## Pool de workers (`WorkerPool`)

```go
package main

import (
	"context"
	"encoding/json"
	"time"

	"github.com/promovaweb/go-sdk/infra/queue"
)

func runWorkers(ctx context.Context) error {
	q := queue.NewMemoryQueue()
	pool := queue.NewWorkerPool(
		q,
		queue.WithConcurrency(4),
		queue.WithPollInterval(25*time.Millisecond),
		queue.WithBaseBackoff(100*time.Millisecond),
	)

	if err := pool.Register("email.send", func(ctx context.Context, job queue.Job) error {
		return nil
	}); err != nil {
		return err
	}

	if _, err := q.Enqueue(ctx, queue.Job{
		Type:        "email.send",
		TenantID:    "acme",
		Payload:     json.RawMessage(`{"to":"ana@acme.com"}`),
		MaxAttempts: 3,
	}); err != nil {
		return err
	}

	return pool.Run(ctx)
}
```

## Regras práticas

- Opções do `WorkerPool`: `WithConcurrency`, `WithPollInterval`, `WithBaseBackoff`, `WithOnError`, `WithOnComplete`.
- Panics em handlers são capturados pelo `WorkerPool`, convertidos em erro e tratados com `Nack` e backoff exponencial (`baseBackoff * 2^(attempts-1)`).
- Jobs cujo `Type` não possui handler registrado recebem `ErrUnknownHandler` e são movidos para a dead-letter queue.
- Ao cancelar `ctx`, `WorkerPool.Run` para de consumir novos jobs e aguarda todos os jobs em andamento concluírem `Ack` ou `Nack` antes de retornar `nil`.
- Em testes offline de agendamento e retry, use `NewMemoryQueue(WithClock(...))` e valide concorrência com `go test -race`.
