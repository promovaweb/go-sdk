# Usar `scheduler`

O módulo `github.com/promovaweb/go-sdk/infra/scheduler` fornece um agendador cron
distribuído em Go puro sobre `cache.Store` e `queue.Queue`, com parser cron de
5 campos, fuso horário, lock anti-duplicidade por minuto e shutdown gracioso.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/scheduler
```

## Parser cron e helpers

- `scheduler.ParseCron(expr)`: suporta 5 campos (`minuto hora dia mes dia-da-semana`), `*`, `*/n`, listas (`1,15`), intervalos (`1-5`) e atalhos `@hourly`, `@daily`, `@weekly` e `@monthly`.
- `Schedule.Matches(t)` verifica correspondência no fuso horário de `t`.
- `Schedule.Next(after)` retorna a próxima ocorrência estritamente após `after`, preservando `after.Location()`.
- Helpers de expressão: `EveryMinute()`, `Hourly()`, `DailyAt(hour, minute)`, `WeeklyOn(weekday, hour, minute)`.

## Lock anti-duplicidade

- Interface `scheduler.Locker`: `Acquire(ctx, key, ttl) (bool, error)`.
- `scheduler.NewMemoryLocker(opts...)`: lock thread-safe em memória (com `WithLockerClock` para testes).
- `scheduler.CacheLocker(store)`: adapta qualquer `cache.Store` para coordenar múltiplas réplicas.
- Em `Tick`, cada tarefa devida usa a chave `<name>:<YYYYMMDDHHMM>` no fuso configurado.

## Agendador e integração com `queue.Queue`

```go
package main

import (
	"context"
	"encoding/json"
	"time"

	"github.com/promovaweb/go-sdk/infra/cache"
	"github.com/promovaweb/go-sdk/infra/queue"
	"github.com/promovaweb/go-sdk/infra/scheduler"
)

func runScheduler(ctx context.Context, store cache.Store, q queue.Queue) error {
	loc, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		return err
	}

	s := scheduler.New(
		scheduler.WithLocation(loc),
		scheduler.WithLocker(scheduler.CacheLocker(store)),
	)

	if err := s.RegisterJob("daily-digest", scheduler.DailyAt(9, 0), q, queue.Job{
		Type:        "email.digest",
		TenantID:    "acme",
		Payload:     json.RawMessage(`{"period":"daily"}`),
		MaxAttempts: 3,
	}); err != nil {
		return err
	}

	return s.Run(ctx)
}
```

## Regras práticas

- Opções de `scheduler.New`: `WithClock`, `WithLocation`, `WithLocker`, `WithOnError`, `WithLockTTL`, `WithTickInterval`.
- `Tick(ctx)` recupera panics como `ErrTaskPanic`, registra falhas em `TickReport.Failed`, chama `WithOnError` e continua avaliando as demais tarefas.
- `Run(ctx)` encerra de forma graciosa retornando `nil` quando `ctx` é cancelado.
- Em testes offline, injete o mesmo relógio via `scheduler.WithClock`, `cache.WithClock` e `queue.WithClock` e valide com `go test -race`.
