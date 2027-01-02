# Usar `queue`

O módulo `github.com/promovaweb/go-sdk/infra/queue` implementa uma fila de jobs em background com agendamento futuro, dead-letter queue e pool de workers com shutdown gracioso, usando exclusivamente a biblioteca padrão do Go (stdlib pura).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/queue
```

## Quando usar e integrações recomendadas

Use `infra/queue` para executar tarefas demoradas ou sujeitas a falhas transitórias (e-mails, webhooks, sincronizações por tenant) sem bloquear requisições HTTP nem exigir broker externo em desenvolvimento e testes.

- **`infra/jobs`**: camada superior que adiciona dispatch tipado em JSON, `Chain`, `Batch` e propagação automática de `tenant_id`.
- **`core/tenant`**: preencha `queue.Job.TenantID` ao enfileirar e restaure o tenant no contexto do handler.

## Exemplo completo de uso

```go
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/promovaweb/go-sdk/infra/queue"
)

func main() {
	q := queue.NewMemoryQueue(queue.WithDefaultMaxAttempts(3))
	var tries atomic.Int32

	pool := queue.NewWorkerPool(
		q,
		queue.WithConcurrency(2),
		queue.WithPollInterval(10*time.Millisecond),
		queue.WithBaseBackoff(20*time.Millisecond),
		queue.WithOnError(func(job queue.Job, err error) {
			fmt.Printf("[erro] job=%s tentativa=%d/%d err=%v\n",
				job.ID, job.Attempts, job.MaxAttempts, err)
		}),
		queue.WithOnComplete(func(job queue.Job) {
			fmt.Printf("[ok] job=%s tentativa=%d\n", job.ID, job.Attempts)
		}),
	)

	if err := pool.Register("webhook.deliver", func(ctx context.Context, job queue.Job) error {
		if tries.Add(1) < 2 {
			return errors.New("falha temporária")
		}
		return nil
	}); err != nil {
		panic(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	_, err := q.Enqueue(ctx, queue.Job{
		Type:        "webhook.deliver",
		TenantID:    "acme",
		Payload:     json.RawMessage(`{"url":"https://example.com/hook"}`),
		MaxAttempts: 3,
	})
	if err != nil {
		panic(err)
	}

	if err := pool.Run(ctx); err != nil {
		panic(err)
	}
}
```

## Principais tipos, opções `With*` e métodos

- **`Job`**: `ID`, `Type`, `TenantID`, `Payload json.RawMessage`, `Attempts`, `MaxAttempts`, `RunAt`, `CreatedAt`, `LastError`, `Metadata map[string]string`, `Validate()`, `Clone()`.
- **`Queue`**: interface com `Enqueue`, `Dequeue`, `Ack`, `Nack`, `DeadLetters`.
- **`HandlerFunc`**: `func(ctx context.Context, job Job) error`.
- **`MemoryQueue`**: `NewMemoryQueue(opts...)`, `Pending()`, `InFlight()`. Opções: `WithClock(fn)`, `WithDefaultMaxAttempts(n)` (padrão `3`).
- **`WorkerPool`**: `NewWorkerPool(q, opts...)`, `Register(jobType, fn)`, `Run(ctx)`.
- **Opções do pool**: `WithConcurrency`, `WithPollInterval`, `WithBaseBackoff`, `WithOnError`, `WithOnComplete`.

## Ciclo de vida de um job

1. **`Enqueue`**: valida `Type`, gera `ID` se vazio, aplica `MaxAttempts` padrão (`3`) e preenche `CreatedAt` e `RunAt`.
2. **`Dequeue`**: seleciona o job pronto com menor `RunAt` (`RunAt <= now`), incrementa `Attempts` e move para `inFlight`; sem job pronto retorna `(nil, ErrEmpty)`.
3. **`Ack`**: remove o job de `inFlight` após sucesso.
4. **`Nack`**: grava `LastError`; se `Attempts >= MaxAttempts` ou `cause` envolve `ErrUnknownHandler`, move para dead-letter queue; caso contrário, reagenda com `RunAt = retryAt`.
5. **`DeadLetters`**: retorna cópias defensivas dos jobs esgotados ou sem handler registrado.

## Erros sentinela

`ErrEmpty`, `ErrJobNotFound`, `ErrInvalidJob`, `ErrInvalidHandler`, `ErrDuplicateHandler`, `ErrUnknownHandler`, `ErrNilQueue`.

## Regras práticas e testes offline

- Panics em handlers são capturados pelo `WorkerPool`, convertidos em erro e tratados com `Nack` e backoff exponencial (`baseBackoff * 2^(attempts-1)`).
- Ao cancelar `ctx`, `WorkerPool.Run` para de puxar novos jobs e aguarda os em andamento concluírem `Ack` ou `Nack` antes de retornar `nil`.
- Em testes de agendamento e retry, use `NewMemoryQueue(WithClock(...))` e valide concorrência com `go test -race ./infra/queue/...`.

## Links

- README: https://github.com/promovaweb/go-sdk/blob/main/infra/queue/README.md
- Guia completo: https://github.com/promovaweb/go-sdk/blob/main/docs/modules/queue.md
