# Módulo `jobs`

O módulo `github.com/promovaweb/go-sdk/infra/jobs` oferece uma camada ergonômica sobre `github.com/promovaweb/go-sdk/infra/queue` para despachar jobs tipados em JSON, executar cadeias sequenciais (`Chain`) e coordenar lotes rastreados (`Batch`) com callbacks de ciclo de vida, usando apenas a biblioteca padrão do Go além de `queue` e `tenant`.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/jobs
```

- **Import path:** `github.com/promovaweb/go-sdk/infra/jobs`
- **Go:** `1.27+`
- **Dependências:** `github.com/promovaweb/go-sdk/infra/queue` e `github.com/promovaweb/go-sdk/core/tenant`.

---

## Visão Geral

Trabalhar diretamente com `queue.Job` exige serializar e desserializar payloads manualmente, propagar o tenant em cada chamada e construir controle próprio para execuções em sequência ou em lote. O módulo `jobs` resolve esses pontos com três blocos complementares:

1. **Dispatcher e Handlers Tipados (`Dispatcher`, `PendingDispatch`, `Register[T]`):** cada job implementa `JobType() string`, é serializado automaticamente para JSON e enviado com builder fluente (`OnQueue`, `Delay`, `MaxAttempts`, `WithMetadata`). Se houver tenant em `ctx` via `tenant.FromContext`, ele é propagado para `queue.Job.TenantID` e restaurado no contexto do handler registrado com `Register[T]`.
2. **Execução Sequencial (`Chain`):** `NewChain(jobs...)` executa ou despacha jobs em ordem estrita. Quando o passo `i` retorna erro, todos os passos seguintes são abortados e o callback opcional `OnFailure(stepIndex, err)` é acionado.
3. **Lotes Rastreados (`Batch`, `BatchStore`, `MemoryBatchStore`):** `NewBatch(name, jobs...)` persiste o estado inicial em `BatchStore`, enfileira todos os jobs marcados com `MetaBatchID` e controla o progresso via `RecordSuccess`, `RecordFailure` e `Cancel`, disparando `Then` (tudo concluído sem erros), `Catch` (no primeiro erro) e `Finally` (sempre ao finalizar o lote).

---

## Exemplos Práticos

### Dispatch Tipado com Propagação de Tenant

```go
q := queue.NewMemoryQueue()
dispatcher := jobs.NewDispatcher(q)
pool := queue.NewWorkerPool(q, queue.WithConcurrency(2))

err := jobs.Register(pool, "email.send", func(ctx context.Context, j SendEmail) error {
	tid, _ := tenant.FromContext(ctx)
	fmt.Printf("tenant=%s to=%s\n", tid, j.To)
	return nil
})
if err != nil {
	return err
}

ctx := tenant.MustWithTenant(context.Background(), "acme")
_, err = dispatcher.
	Dispatch(ctx, SendEmail{To: "ana@acme.com"}).
	OnQueue("emails").
	Delay(5 * time.Second).
	MaxAttempts(3).
	WithMetadata("source", "api").
	Send()
```

### Chain com Abortamento em Caso de Erro

```go
chain := jobs.NewChain(
	ValidateOrder{ID: "ord_1"},
	ChargeCard{ID: "ord_1"},
	IssueInvoice{ID: "ord_1"},
).OnFailure(func(step int, err error) {
	log.Printf("falha no passo %d: %v", step, err)
})

err := chain.Run(ctx, func(ctx context.Context, j jobs.Job) error {
	return executeStep(ctx, j)
})
```

### Batch Integrado ao `queue.WorkerPool`

```go
batch, err := dispatcher.NewBatch("sync-contatos", jobA, jobB, jobC).
	AllowFailures().
	MaxAttempts(2).
	Then(func(s jobs.BatchState) {
		log.Printf("lote %s concluído: %d jobs", s.Name, s.Processed)
	}).
	Catch(func(s jobs.BatchState, err error) {
		log.Printf("primeiro erro em %s: %v", s.Name, err)
	}).
	Finally(func(s jobs.BatchState) {
		log.Printf("fim do lote %s: ok=%d falhas=%d", s.Name, s.Processed, s.Failed)
	}).
	Dispatch(ctx)
if err != nil {
	return err
}

pool := queue.NewWorkerPool(
	q,
	queue.WithConcurrency(4),
	queue.WithOnComplete(func(j queue.Job) { batch.OnJobComplete(ctx, j) }),
	queue.WithOnError(func(j queue.Job, err error) { batch.OnJobError(ctx, j, err) }),
)
```

---

## Referência da API

### Dispatcher e Registro

- `Job`: interface com `JobType() string`.
- `NewDispatcher(q queue.Queue, opts ...DispatcherOption) *Dispatcher`: aceita `WithClock`, `WithDefaultQueueName`, `WithNamedQueue` e `WithBatchStore`.
- `PendingDispatch`: builder fluente com `OnQueue`, `Delay`, `MaxAttempts`, `WithMetadata`, `WithTenant` e `Send() (queue.Job, error)`.
- `Register[T Job](pool *queue.WorkerPool, jobType string, fn func(context.Context, T) error) error`: decodifica JSON tipado e restaura tenant no contexto antes de invocar `fn`.

### Chains

- `NewChain(jobs ...Job) *Chain`: configura uma sequência ordenada de jobs.
- Métodos fluentes: `OnFailure(func(stepIndex int, err error))`, `OnQueue`, `MaxAttempts`, `WithMetadata`.
- Execução: `Run(ctx, runner)` para execução direta em sequência e `Dispatch(ctx, dispatcher)` para enfileiramento ordenado com `MetaChainID` e `MetaChainStep`.

### Batches

- `BatchState`: `ID`, `Name`, `Total`, `Processed`, `Failed`, `Cancelled`, `CreatedAt`, `FinishedAt *time.Time`, `Errors []string`, além de `Clone()`, `Pending()`, `Finished()` e `HasFailures()`.
- `BatchStore`: interface com `Create`, `Get` e `Update`, implementada em memória por `NewMemoryBatchStore()`.
- `BatchBuilder`: `NewBatch(name, jobs...)` (ou `dispatcher.NewBatch(name, jobs...)`) com `WithDispatcher`, `WithQueue`, `WithStore`, `WithClock`, `AllowFailures`, `OnQueue`, `Delay`, `MaxAttempts`, `WithMetadata`, `Then`, `Catch`, `Finally` e `Dispatch(ctx)`.
- `Batch`: `ID()`, `Jobs()`, `State(ctx)`, `RecordSuccess(ctx)`, `RecordFailure(ctx, err)`, `Cancel(ctx)`, `OnJobComplete(ctx, job)` e `OnJobError(ctx, job, err)`.

### Erros Sentinela

- `ErrNilQueue`, `ErrNilDispatcher`, `ErrNilJob`, `ErrInvalidJobType`, `ErrNilPool`, `ErrNilHandler`, `ErrNilRunner`, `ErrEmptyChain`, `ErrBatchNotFound`, `ErrNilBatchStore`.
