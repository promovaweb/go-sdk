# Usar `jobs`

O módulo `github.com/promovaweb/go-sdk/infra/jobs` fornece dispatch fluente com payloads tipados em JSON, cadeias sequenciais (`Chain`) e lotes rastreados (`Batch`) sobre qualquer `queue.Queue`, com propagação automática de tenant via `tenant.FromContext`.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/jobs
```

## Dispatch tipado e `Register[T]`

- Implemente a interface `jobs.Job` (`JobType() string`) na struct do payload.
- Crie o dispatcher com `jobs.NewDispatcher(q, opts...)` (opções: `WithClock`, `WithDefaultQueueName`, `WithNamedQueue`, `WithBatchStore`).
- Enfileire via `dispatcher.Dispatch(ctx, job).OnQueue(name).Delay(d).MaxAttempts(n).WithMetadata(k, v).Send()`.
- Se `ctx` carregar um tenant (`tenant.WithTenant`), `Send()` preenche `queue.Job.TenantID` automaticamente.
- Registre handlers tipados com `jobs.Register(pool, "tipo.job", func(ctx context.Context, j MeuJob) error { ... })`, que decodifica o JSON em `MeuJob` e restaura `TenantID` no contexto do handler.

```go
q := queue.NewMemoryQueue()
d := jobs.NewDispatcher(q)
pool := queue.NewWorkerPool(q, queue.WithConcurrency(4))

_ = jobs.Register(pool, "email.welcome", func(ctx context.Context, j WelcomeEmail) error {
	tid, _ := tenant.FromContext(ctx)
	_ = tid
	return nil
})

ctx := tenant.MustWithTenant(context.Background(), "acme")
_, _ = d.Dispatch(ctx, WelcomeEmail{To: "ana@acme.com"}).
	OnQueue("emails").
	Delay(10 * time.Second).
	MaxAttempts(3).
	Send()
```

## Execução sequencial (`Chain`)

- Crie com `jobs.NewChain(job1, job2, job3)` e configure `OnFailure(func(stepIndex int, err error))`.
- Use `chain.Run(ctx, runner)` para executar em sequência estrita, abortando os próximos passos ao primeiro erro.
- Use `chain.Dispatch(ctx, dispatcher)` para enfileirar os passos em ordem com metadados `MetaChainID` e `MetaChainStep`.

## Lotes rastreados (`Batch`)

- Crie com `dispatcher.NewBatch(name, jobs...)` ou `jobs.NewBatch(name, jobs...).WithQueue(q)`.
- Configure `AllowFailures()`, `Then(fn)`, `Catch(fn)` e `Finally(fn)` antes de chamar `Dispatch(ctx)`.
- Acompanhe conclusões com `batch.RecordSuccess(ctx)`, `batch.RecordFailure(ctx, err)` e `batch.Cancel(ctx)`, ou conecte diretamente ao `queue.WorkerPool` via `batch.OnJobComplete` e `batch.OnJobError`.
- Sem `AllowFailures()`, o primeiro erro cancela e finaliza o lote imediatamente; com `AllowFailures()`, `Catch` dispara apenas no primeiro erro e `Finally` dispara quando o último job termina.

## Regras práticas

- Em testes offline, combine `queue.NewMemoryQueue(queue.WithClock(...))` com `jobs.WithClock(...)` e `jobs.NewMemoryBatchStore()`.
- Sempre valide concorrência em lotes com `go test -race`.
- Para rotear nomes de filas para instâncias distintas de `queue.Queue`, use `jobs.WithNamedQueue("emails", emailsQueue)` no `NewDispatcher`.
