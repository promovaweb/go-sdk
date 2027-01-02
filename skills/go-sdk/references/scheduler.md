# `infra/scheduler` — Agendador Cron Distribuído

Agendador cron distribuído em Go sobre `infra/cache`, `infra/queue` e `database/sql`. Oferece parser cron de 5 campos, fuso horário, lock anti-duplicidade, histórico de execuções com migrations SQL, retries, controle operacional em runtime e notificações de falha/recuperação.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/scheduler
```

Import path: `github.com/promovaweb/go-sdk/infra/scheduler` (depende de `infra/cache` e `infra/queue`).

## Quando Usar e Integrações

- **Tarefas recorrentes em múltiplas réplicas**: usar `CacheLocker(store)` para evitar execuções duplicadas no mesmo minuto.
- **Despacho assíncrono**: usar `RegisterJob` para enfileirar `queue.Job` na fila no horário agendado.
- **Integrações recomendadas**:
  - `infra/cache`: lock distribuído via `CacheLocker`.
  - `infra/queue`: enfileiramento de jobs com `RegisterJob`.
  - `infra/notify`: alertas via `WithNotifier` em falha, recuperação ou sucesso.

## Exemplo Completo de Uso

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
		scheduler.WithTableName("scheduler_executions"),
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
			log.Printf("[scheduler] tipo=%s tarefa=%s status=%s",
				ev.Type, ev.TaskName, ev.Record.Status)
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

## Principais Tipos, Opções e Erros

### Cron e Helpers

- `ParseCron(expr string) (*Schedule, error)` — 5 campos (`*`, `*/n`, `1,15`, `1-5`) e atalhos `@hourly`, `@daily`, `@weekly`, `@monthly`.
- `(*Schedule).Matches(t time.Time) bool` e `(*Schedule).Next(after time.Time) time.Time`.
- Helpers: `EveryMinute()`, `Hourly()`, `DailyAt(hour, minute)`, `WeeklyOn(weekday, hour, minute)`.

### Opções do `Scheduler` e das Tarefas

- `New(opts ...Option)`: `WithClock`, `WithLocation`, `WithLocker`, `WithOnError`, `WithLockTTL`, `WithTickInterval`, `WithExecutionStore`, `WithNotifier`, `WithNotifyOnSuccess`.
- `Register(name, cronExpr, fn, opts...)` e `RegisterJob(name, cronExpr, q, job, opts...)`.
- `TaskOption`: `WithMaxRetries(n)`, `WithRetryDelay(d)`.
- Runtime: `Tick(ctx)`, `Run(ctx)`, `ListTasks()`, `ListRuns(ctx, RunFilter)`, `GetTaskStats(ctx, taskName)`, `PauseTask(name)`, `ResumeTask(name)`, `TriggerNow(ctx, name)`.

### Lock, Histórico e Erros Sentinela

- `Locker`: `NewMemoryLocker(WithLockerClock(...))` e `CacheLocker(store)`.
- `ExecutionStore`: `Save`, `Get`, `List`, `Stats` (`NewMemoryExecutionStore`, `NewSQLExecutionStore`).
- Eventos em `WithNotifier`: `NotifyFailure`, `NotifyRecovery`, `NotifySuccess`.
- Erros: `ErrInvalidCron`, `ErrInvalidLockKey`, `ErrNilStore`, `ErrInvalidTask`, `ErrDuplicateTask`, `ErrNilQueue`, `ErrTaskPanic`, `ErrRunNotFound`, `ErrTaskNotFound`, `ErrNilDB`, `ErrInvalidTableName`.

## Migrations SQL & SQLStore

- `scheduler.Migrations() fs.FS` entrega `0001_create_scheduler_tables.sql` embutido.
- `scheduler.NewSQLExecutionStore(db, opts...)` aceita `WithTableName` e `WithPlaceholderStyle` (zero CGO).
- Exportação para Laravel:

```bash
gosdk migrations export --modules scheduler --format laravel
```

## Verificação Offline

```bash
cd infra/scheduler && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

## Referências

- README: https://github.com/promovaweb/go-sdk/blob/main/infra/scheduler/README.md
- Guia completo: https://github.com/promovaweb/go-sdk/blob/main/docs/modules/scheduler.md
