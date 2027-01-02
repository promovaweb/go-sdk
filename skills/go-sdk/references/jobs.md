# Usar `jobs`

O módulo `github.com/promovaweb/go-sdk/infra/jobs` fornece uma camada ergonômica sobre `github.com/promovaweb/go-sdk/infra/queue` para dispatch fluente com payloads tipados em JSON, cadeias sequenciais (`Chain`) e lotes rastreados (`Batch`), com propagação automática de tenant via `tenant.FromContext`.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/jobs
```

## Quando usar e integrações recomendadas

Use `infra/jobs` quando trabalhar com `queue.Job` diretamente exigir serialização JSON repetitiva, propagação manual de `tenant_id` ou coordenação de workflows em sequência/lote.

- **`infra/queue`**: backend de fila (`MemoryQueue` ou implementação customizada de `queue.Queue`) e `WorkerPool`.
- **`core/tenant`**: `Send()` preenche `queue.Job.TenantID` automaticamente a partir de `tenant.FromContext(ctx)`, e `Register[T]` restaura o tenant no contexto do handler.
- **`infra/notify`**: dispare notificações assíncronas ou finalize lotes enviando alertas de conclusão/erro.

## Exemplo completo de uso

```go
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/infra/jobs"
	"github.com/promovaweb/go-sdk/infra/queue"
)

type WelcomeEmail struct {
	To string `json:"to"`
}

func (WelcomeEmail) JobType() string { return "email.welcome" }

func main() {
	q := queue.NewMemoryQueue()
	d := jobs.NewDispatcher(q, jobs.WithDefaultQueueName("default"))

	ctx := tenant.MustWithTenant(context.Background(), "acme")

	// Dispatch tipado com propagação automática de tenant.
	_, err := d.Dispatch(ctx, WelcomeEmail{To: "ana@acme.com"}).
		OnQueue("emails").
		Delay(5 * time.Second).
		MaxAttempts(3).
		WithMetadata("source", "api").
		Send()
	if err != nil {
		log.Fatal(err)
	}

	// Lote rastreado com callbacks de ciclo de vida.
	batch, err := d.NewBatch("sync-boas-vindas",
		WelcomeEmail{To: "a@acme.com"},
		WelcomeEmail{To: "b@acme.com"},
	).
		AllowFailures().
		Then(func(s jobs.BatchState) { fmt.Printf("ok=%d\n", s.Processed) }).
		Catch(func(s jobs.BatchState, err error) { fmt.Printf("erro=%v\n", err) }).
		Finally(func(s jobs.BatchState) { fmt.Printf("fim=%s\n", s.ID) }).
		Dispatch(ctx)
	if err != nil {
		log.Fatal(err)
	}

	pool := queue.NewWorkerPool(
		q,
		queue.WithConcurrency(4),
		queue.WithOnComplete(func(j queue.Job) { batch.OnJobComplete(ctx, j) }),
		queue.WithOnError(func(j queue.Job, err error) { batch.OnJobError(ctx, j, err) }),
	)
	_ = jobs.Register(pool, "email.welcome", func(ctx context.Context, j WelcomeEmail) error {
		tid, _ := tenant.FromContext(ctx)
		fmt.Printf("tenant=%s to=%s\n", tid, j.To)
		return nil
	})
	_ = pool.Run(ctx)
}
```

## Principais tipos, opções `With*` e métodos

- **Interface `Job`**: `JobType() string`.
- **`Dispatcher`**: `NewDispatcher(q queue.Queue, opts ...DispatcherOption) *Dispatcher`, `Dispatch(ctx, job)`, `NewBatch(name, jobs...)`.
- **Opções `With*`**: `WithClock`, `WithDefaultQueueName`, `WithNamedQueue`, `WithBatchStore`.
- **`PendingDispatch`**: `OnQueue`, `Delay`, `MaxAttempts`, `WithMetadata`, `WithTenant`, `Send() (queue.Job, error)`.
- **Handler tipado**: `Register[T Job](pool *queue.WorkerPool, jobType string, fn func(context.Context, T) error) error`.
- **`Chain`**: `NewChain(jobs ...Job)`, `OnFailure(func(stepIndex int, err error))`, `OnQueue`, `MaxAttempts`, `WithMetadata`, `Run`, `Dispatch`.
- **`BatchBuilder`**: `NewBatch(name, jobs...)`, `WithDispatcher`, `WithQueue`, `WithStore`, `WithClock`, `AllowFailures`, `Then`, `Catch`, `Finally`, `Dispatch`.
- **`Batch`**: `ID()`, `Jobs()`, `State(ctx)`, `RecordSuccess(ctx)`, `RecordFailure(ctx, err)`, `Cancel(ctx)`, `OnJobComplete(ctx, job)`, `OnJobError(ctx, job, err)`.
- **`BatchState`**: `ID`, `Name`, `Total`, `Processed`, `Failed`, `Cancelled`, `CreatedAt`, `FinishedAt`, `Errors`, `Clone()`, `Pending()`, `Finished()`, `HasFailures()`.
- **`BatchStore`**: `Create`, `Get`, `Update`; implementação em memória via `NewMemoryBatchStore()`.

## Erros sentinela

`ErrNilQueue`, `ErrNilDispatcher`, `ErrNilJob`, `ErrInvalidJobType`, `ErrNilPool`, `ErrNilHandler`, `ErrNilRunner`, `ErrEmptyChain`, `ErrBatchNotFound`, `ErrNilBatchStore`.

## Regras práticas e testes offline

- Em `Chain`, quando o passo `i` retorna erro, os próximos passos são abortados e `OnFailure(i, err)` é acionado.
- Em `Batch`, sem `AllowFailures()`, o primeiro erro cancela e finaliza o lote; com `AllowFailures()`, `Catch` dispara apenas no primeiro erro e `Finally` dispara quando o último job termina.
- Combine `queue.NewMemoryQueue(queue.WithClock(...))`, `jobs.WithClock(...)` e `jobs.NewMemoryBatchStore()` para testes determinísticos com `go test -race ./infra/jobs/...`.

## Links

- README: https://github.com/promovaweb/go-sdk/blob/main/infra/jobs/README.md
- Guia completo: https://github.com/promovaweb/go-sdk/blob/main/docs/modules/jobs.md
