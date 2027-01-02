# Módulo `queue`

O módulo `github.com/promovaweb/go-sdk/infra/queue` implementa uma fila de jobs em background com agendamento futuro, dead-letter queue e pool de workers com shutdown gracioso, usando exclusivamente a biblioteca padrão do Go.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/queue
```

- **Import path:** `github.com/promovaweb/go-sdk/infra/queue`
- **Go:** `1.27+`
- **Dependências externas:** nenhuma (stdlib pura).

---

## Visão Geral

Tarefas demoradas ou sujeitas a falhas transitórias (envio de e-mails, entregas de webhooks, cobranças, sincronizações por tenant) não devem bloquear requisições HTTP nem depender de infraestrutura pesada durante o desenvolvimento e os testes. O módulo `queue` resolve esse cenário com quatro garantias:

1. **Contrato desacoplado (`Queue`):** abstrai `Enqueue`, `Dequeue`, `Ack`, `Nack` e `DeadLetters`, permitindo começar com `MemoryQueue` e trocar por um backend persistente sem alterar os handlers.
2. **Agendamento e retries previsíveis:** `MemoryQueue` respeita `RunAt` com relógio injetável (`WithClock`), controla itens em andamento (`inFlight`), reagenda falhas e envia jobs esgotados para a dead-letter queue.
3. **Execução segura no `WorkerPool`:** panics em handlers são capturados e convertidos em erro de tentativa; falhas aplicam backoff exponencial (`baseBackoff * 2^(attempts-1)`); jobs sem handler registrado vão diretamente para a dead-letter queue com `ErrUnknownHandler`.
4. **Shutdown gracioso:** ao cancelar o `context.Context` passado para `Run`, os workers deixam de puxar novos jobs e aguardam todos os jobs em andamento concluírem seu `Ack` ou `Nack` antes de encerrar.

---

## Exemplos Práticos

### WorkerPool com Backoff e Callbacks de Observabilidade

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
	q := queue.NewMemoryQueue()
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
			fmt.Printf("[ok] job=%s concluído na tentativa %d\n", job.ID, job.Attempts)
		}),
	)

	if err := pool.Register("webhook.deliver", func(ctx context.Context, job queue.Job) error {
		if tries.Add(1) < 2 {
			return errors.New("falha temporária no destino")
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

### Relógio Injetável em Testes Determinísticos

```go
now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
q := queue.NewMemoryQueue(
	queue.WithClock(func() time.Time { return now }),
	queue.WithDefaultMaxAttempts(2),
)

_, err := q.Enqueue(ctx, queue.Job{
	Type:  "report.generate",
	RunAt: now.Add(5 * time.Minute),
})
if err != nil {
	return err
}

// Antes de avançar o relógio, Dequeue retorna ErrEmpty.
now = now.Add(5 * time.Minute)
job, err := q.Dequeue(ctx)
```

---

## Referência da API

### Estruturas e Interfaces

- `Job`: `ID`, `Type`, `TenantID`, `Payload json.RawMessage`, `Attempts`, `MaxAttempts`, `RunAt`, `CreatedAt`, `LastError`, `Metadata map[string]string`, com métodos `Validate()` e `Clone()`.
- `Queue`: `Enqueue`, `Dequeue`, `Ack`, `Nack`, `DeadLetters`.
- `HandlerFunc`: `func(ctx context.Context, job Job) error`.
- `MemoryQueue`: criada via `NewMemoryQueue(opts...)` com `WithClock` e `WithDefaultMaxAttempts`; oferece também `Pending()` e `InFlight()`.
- `WorkerPool`: criado via `NewWorkerPool(q, opts...)` com `WithConcurrency`, `WithPollInterval`, `WithBaseBackoff`, `WithOnError` e `WithOnComplete`; oferece `Register` e `Run`.

### Ciclo de Vida de um Job

1. **`Enqueue`**: valida `Type`, gera `ID` automático se vazio, aplica `MaxAttempts` padrão (`3`) e preenche `CreatedAt` e `RunAt` com o relógio atual.
2. **`Dequeue`**: seleciona o job pronto com menor `RunAt` (`RunAt <= now`), incrementa `Attempts` e move o item para `inFlight`. Se nenhum estiver pronto, retorna `(nil, ErrEmpty)`.
3. **`Ack`**: remove o job de `inFlight` após processamento bem-sucedido.
4. **`Nack`**: grava `LastError` a partir de `cause`; se `Attempts >= MaxAttempts` (ou se `cause` envolver `ErrUnknownHandler`), move o job para a dead-letter queue; caso contrário, reagenda com `RunAt = retryAt`.
5. **`DeadLetters`**: retorna cópias defensivas de todos os jobs que esgotaram tentativas ou não possuíam handler registrado.

### Erros Sentinela

- `ErrEmpty`: fila sem jobs prontos para execução.
- `ErrJobNotFound`: job inexistente em `inFlight` ao chamar `Ack` ou `Nack`.
- `ErrInvalidJob`: job com `Type` vazio ou contadores negativos.
- `ErrInvalidHandler`: tipo vazio ou handler `nil` em `WorkerPool.Register`.
- `ErrDuplicateHandler`: handler duplicado para o mesmo `jobType`.
- `ErrUnknownHandler`: job sem handler registrado no `WorkerPool`.
- `ErrNilQueue`: `WorkerPool.Run` chamado sem fila configurada.
