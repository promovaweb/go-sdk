# Usar `scheduler`

O módulo `github.com/promovaweb/go-sdk/infra/scheduler` fornece um agendador cron
distribuído em Go puro sobre `cache.Store`, `queue.Queue` e `database/sql`, com
parser cron de 5 campos, fuso horário, lock anti-duplicidade, histórico de
execuções, retries, controle operacional e notificações.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/scheduler
```

## Parser cron e helpers

- `scheduler.ParseCron(expr)`: suporta 5 campos (`minuto hora dia mes dia-da-semana`), `*`, `*/n`, listas (`1,15`), intervalos (`1-5`) e atalhos `@hourly`, `@daily`, `@weekly` e `@monthly`.
- `Schedule.Matches(t)` e `Schedule.Next(after)`.
- Helpers: `EveryMinute()`, `Hourly()`, `DailyAt(hour, minute)`, `WeeklyOn(weekday, hour, minute)`.

## Lock anti-duplicidade

- Interface `scheduler.Locker`: `Acquire(ctx, key, ttl) (bool, error)`.
- `scheduler.NewMemoryLocker(opts...)` e `scheduler.CacheLocker(store)`.
- Em `Tick`, cada tarefa devida usa a chave `<name>:<YYYYMMDDHHMM>` no fuso configurado.

## Histórico de execuções e migrations

- `scheduler.ExecutionStore` (`Save`, `Get`, `List`, `Stats`).
- `scheduler.NewMemoryExecutionStore()` (padrão interno do `Scheduler`).
- `scheduler.NewSQLExecutionStore(db, opts...)` sobre `*sql.DB` sem CGO (`WithTableName`, `WithPlaceholderStyle`).
- `scheduler.Migrations()` retorna `fs.FS` com `0001_create_scheduler_tables.sql`.

## Controle operacional, retries e notificações

- Opções do `Scheduler`: `WithClock`, `WithLocation`, `WithLocker`, `WithOnError`, `WithLockTTL`, `WithTickInterval`, `WithExecutionStore`, `WithNotifier`, `WithNotifyOnSuccess`.
- Opções por tarefa em `Register`/`RegisterJob`: `WithMaxRetries(n)`, `WithRetryDelay(d)`.
- Controle em runtime: `ListTasks()`, `ListRuns(ctx, RunFilter)`, `GetTaskStats(ctx, taskName)`, `PauseTask(name)`, `ResumeTask(name)`, `TriggerNow(ctx, name)`.
- Notificações: `NotifyFailure` em erro/panic, `NotifyRecovery` no primeiro sucesso após falha, e `NotifySuccess` quando `WithNotifyOnSuccess(true)`.

## Regras práticas

- `Tick(ctx)` recupera panics como `ErrTaskPanic`, registra falhas em `TickReport.Failed` e no `ExecutionStore`, chama `WithOnError`/`WithNotifier` e continua avaliando as demais tarefas.
- `Run(ctx)` encerra de forma graciosa retornando `nil` quando `ctx` é cancelado.
- Em testes offline, injete o mesmo relógio via `scheduler.WithClock`, `cache.WithClock` e `queue.WithClock` e valide com `go test -race`.
