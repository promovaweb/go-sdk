# Módulo `scheduler`

O módulo `github.com/promovaweb/go-sdk/infra/scheduler` implementa um agendador cron distribuído construído sobre `cache.Store`, `queue.Queue` e `database/sql`, usando apenas a biblioteca padrão do Go.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/scheduler
```

- **Import path:** `github.com/promovaweb/go-sdk/infra/scheduler`
- **Go:** `1.27+`
- **Dependências:** biblioteca padrão do Go, `github.com/promovaweb/go-sdk/infra/cache` e `github.com/promovaweb/go-sdk/infra/queue`.

---

## Visão Geral

O módulo `scheduler` combina seis recursos integrados:

1. **Parser cron de 5 campos (`Schedule`):** interpreta `minuto hora dia mes dia-da-semana` com `*`, `*/n`, listas (`1,15`), intervalos (`1-5`) e atalhos `@hourly`, `@daily`, `@weekly` e `@monthly`, além de helpers como `DailyAt` e `WeeklyOn`.
2. **Lock anti-duplicidade (`Locker`):** adquire `<nome>:<YYYYMMDDHHMM>` antes de executar cada tarefa devida. Com `CacheLocker(store)`, múltiplas réplicas evitam duplicidade no mesmo minuto.
3. **Integração com `queue.Queue`:** `RegisterJob` enfileira uma cópia defensiva de um `queue.Job` sempre que a expressão cron corresponder.
4. **Histórico de execuções (`ExecutionStore`):** grava `ExecutionRecord` em `MemoryExecutionStore` (padrão) ou `SQLExecutionStore` sobre `*sql.DB` (zero CGO), com migrations SQL embutidas em `Migrations() fs.FS`.
5. **Controle operacional e retries:** suporte a `PauseTask`, `ResumeTask`, `TriggerNow`, `ListTasks`, `ListRuns`, `GetTaskStats` e retries por tarefa (`WithMaxRetries`, `WithRetryDelay`).
6. **Notificações de falha e recuperação:** `WithNotifier` dispara `NotifyFailure`, `NotifyRecovery` (quando a tarefa volta a ter sucesso após uma falha) e `NotifySuccess` opcional (`WithNotifyOnSuccess(true)`).

---

## Exemplos Práticos

### Agendamento com Retries, Histórico SQL e Notificações

```go
package main

import (
	"context"
	"database/sql"
	"log"
	"time"

	"github.com/promovaweb/go-sdk/infra/cache"
	"github.com/promovaweb/go-sdk/infra/scheduler"
)

func setupScheduler(db *sql.DB, cacheStore cache.Store) (*scheduler.Scheduler, error) {
	loc, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		return nil, err
	}

	execStore, err := scheduler.NewSQLExecutionStore(db,
		scheduler.WithPlaceholderStyle(scheduler.PlaceholderDollar),
	)
	if err != nil {
		return nil, err
	}

	s := scheduler.New(
		scheduler.WithLocation(loc),
		scheduler.WithLocker(scheduler.CacheLocker(cacheStore)),
		scheduler.WithExecutionStore(execStore),
		scheduler.WithNotifier(func(ctx context.Context, ev scheduler.NotificationEvent) {
			log.Printf("[scheduler] tipo=%s tarefa=%s status=%s", ev.Type, ev.TaskName, ev.Record.Status)
		}),
	)

	err = s.Register(
		"fechamento-diario",
		scheduler.DailyAt(23, 30),
		func(ctx context.Context) error { return nil },
		scheduler.WithMaxRetries(2),
		scheduler.WithRetryDelay(2*time.Second),
	)
	return s, err
}
```

### Controle Operacional em Tempo de Execução

```go
_ = s.PauseTask("fechamento-diario")
rec, err := s.TriggerNow(ctx, "fechamento-diario")
_ = s.ResumeTask("fechamento-diario")

tasks := s.ListTasks()
runs, _ := s.ListRuns(ctx, scheduler.RunFilter{TaskName: "fechamento-diario", Limit: 20})
stats, _ := s.GetTaskStats(ctx, "fechamento-diario")
```

---

## Referência da API

### Expressões Cron e Helpers

- `ParseCron(expr string) (*Schedule, error)`
- `(*Schedule).Matches(t time.Time) bool` e `(*Schedule).Next(after time.Time) time.Time`
- `EveryMinute()`, `Hourly()`, `DailyAt(hour, minute int)`, `WeeklyOn(weekday time.Weekday, hour, minute int)`

### Locks

- `Locker`: `Acquire(ctx context.Context, key string, ttl time.Duration) (bool, error)`
- `NewMemoryLocker(opts ...MemoryLockerOption) *MemoryLocker` (opção `WithLockerClock`)
- `CacheLocker(store cache.Store) Locker`

### Histórico, Estatísticas e Migrations

- `ExecutionRecord`: `RunID`, `TaskName`, `Expression`, `Status` (`running`/`succeeded`/`failed`/`panicked`/`skipped`), `StartedAt`, `FinishedAt`, `Duration`, `Attempt`, `Error`, `Output`, `NextRunAt`.
- `ExecutionStore`: `Save`, `Get`, `List`, `Stats`.
- `NewMemoryExecutionStore() *MemoryExecutionStore`
- `NewSQLExecutionStore(db *sql.DB, opts ...SQLStoreOption) (*SQLExecutionStore, error)` (`WithTableName`, `WithPlaceholderStyle`).
- `Migrations() fs.FS`: retorna os arquivos SQL embutidos (`0001_create_scheduler_tables.sql`).
- `TaskInfo` e `TaskStats`.

### `Scheduler`

- `New(opts ...Option) *Scheduler`: `WithClock`, `WithLocation`, `WithLocker`, `WithOnError`, `WithLockTTL`, `WithTickInterval`, `WithExecutionStore`, `WithNotifier`, `WithNotifyOnSuccess`.
- `Register(name, cronExpr, fn, opts ...TaskOption) error` e `RegisterJob(name, cronExpr, q, job, opts ...TaskOption) error`.
- `TaskOption`: `WithMaxRetries`, `WithRetryDelay`.
- `Tick(ctx) (TickReport, error)` e `Run(ctx) error`.
- `ListTasks() []TaskInfo`, `ListRuns(ctx, RunFilter) ([]ExecutionRecord, error)`, `GetTaskStats(ctx, taskName) (TaskStats, error)`.
- `PauseTask(name) error`, `ResumeTask(name) error`, `TriggerNow(ctx, name) (ExecutionRecord, error)`.

### Erros Sentinela

- `ErrInvalidCron`, `ErrInvalidLockKey`, `ErrNilStore`, `ErrInvalidTask`, `ErrDuplicateTask`, `ErrNilQueue`, `ErrTaskPanic`, `ErrRunNotFound`, `ErrTaskNotFound`, `ErrNilDB`, `ErrInvalidTableName`.
