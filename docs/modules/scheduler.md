# Módulo `scheduler`

O módulo `github.com/promovaweb/go-sdk/infra/scheduler` implementa um agendador cron distribuído construído sobre `cache.Store` e `queue.Queue`, usando apenas a biblioteca padrão do Go.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/scheduler
```

- **Import path:** `github.com/promovaweb/go-sdk/infra/scheduler`
- **Go:** `1.27+`
- **Dependências:** biblioteca padrão do Go, `github.com/promovaweb/go-sdk/infra/cache` e `github.com/promovaweb/go-sdk/infra/queue`.

---

## Visão Geral

Rotinas periódicas em serviços com múltiplas réplicas (cobranças diárias, relatórios, sincronizações e limpezas) exigem três cuidados principais: avaliação consistente em fuso horário definido, prevenção de execuções duplicadas no mesmo minuto e desacoplamento entre o agendamento e o processamento pesado. O módulo `scheduler` resolve esse fluxo com quatro componentes:

1. **Parser cron de 5 campos (`Schedule`):** interpreta `minuto hora dia mes dia-da-semana` com `*`, `*/n`, listas (`1,15`), intervalos (`1-5`) e atalhos `@hourly`, `@daily`, `@weekly` e `@monthly`, além de helpers legíveis como `DailyAt` e `WeeklyOn`.
2. **Lock anti-duplicidade (`Locker`):** antes de rodar uma tarefa devida, o agendador tenta adquirir a chave `<nome>:<YYYYMMDDHHMM>`. Com `CacheLocker(store)`, múltiplas instâncias ligadas ao mesmo `cache.Store` evitam disparar a mesma tarefa duas vezes no mesmo minuto.
3. **Integração direta com `queue.Queue`:** `RegisterJob` enfileira uma cópia defensiva de um `queue.Job` sempre que a expressão cron corresponder, delegando retries, backoff e dead-letter ao `queue.WorkerPool`.
4. **Execução segura e testável offline:** panics em callbacks são capturados como `ErrTaskPanic` sem interromper as demais tarefas do tick, e `WithClock` permite testar agendas, fusos horários e expiração de locks sem `time.Sleep`.

---

## Exemplos Práticos

### Agendamento com Fuso Horário e `CacheLocker`

```go
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/promovaweb/go-sdk/infra/cache"
	"github.com/promovaweb/go-sdk/infra/scheduler"
)

func main() {
	loc, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		log.Fatal(err)
	}

	store := cache.NewMemoryStore()

	s := scheduler.New(
		scheduler.WithLocation(loc),
		scheduler.WithLocker(scheduler.CacheLocker(store)),
		scheduler.WithOnError(func(name string, err error) {
			log.Printf("[scheduler] tarefa=%s erro=%v", name, err)
		}),
	)

	if err := s.Register("fechamento-diario", scheduler.DailyAt(23, 30), func(ctx context.Context) error {
		fmt.Println("executando fechamento diário em America/Sao_Paulo")
		return nil
	}); err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := s.Run(ctx); err != nil {
		log.Fatal(err)
	}
}
```

### Disparo de Jobs na Fila em Testes Determinísticos

```go
now := time.Date(2027, 1, 1, 10, 0, 0, 0, time.UTC)
q := queue.NewMemoryQueue(queue.WithClock(func() time.Time { return now }))
store := cache.NewMemoryStore(cache.WithClock(func() time.Time { return now }))

s := scheduler.New(
	scheduler.WithClock(func() time.Time { return now }),
	scheduler.WithLocker(scheduler.CacheLocker(store)),
)

if err := s.RegisterJob("sync-faturas", "*/15 * * * *", q, queue.Job{
	Type:        "billing.sync",
	TenantID:    "acme",
	MaxAttempts: 3,
}); err != nil {
	return err
}

report, err := s.Tick(ctx)
if err != nil {
	return err
}
// report.Executed contém "sync-faturas"; um segundo Tick no mesmo minuto registra em report.Skipped.
```

---

## Referência da API

### Expressões Cron e Helpers

- `ParseCron(expr string) (*Schedule, error)`: analisa expressões de 5 campos ou atalhos `@hourly`, `@daily`, `@weekly` e `@monthly`.
- `(*Schedule).Matches(t time.Time) bool`: verifica se `t` corresponde à agenda no fuso horário de `t`.
- `(*Schedule).Next(after time.Time) time.Time`: calcula o próximo minuto válido estritamente após `after`, preservando `after.Location()`.
- `EveryMinute()`, `Hourly()`, `DailyAt(hour, minute int)`, `WeeklyOn(weekday time.Weekday, hour, minute int)`: retornam expressões cron prontas para `Register` e `RegisterJob`.

### Locks

- `Locker`: interface com `Acquire(ctx context.Context, key string, ttl time.Duration) (bool, error)`.
- `MemoryLocker`: criada com `NewMemoryLocker(opts...)` e opção `WithLockerClock`.
- `CacheLocker(store cache.Store) Locker`: adapta qualquer `cache.Store` com prefixo interno de chave `scheduler:lock:`.

### `Scheduler` e Relatório

- `New(opts ...Option) *Scheduler`: opções `WithClock`, `WithLocation`, `WithLocker`, `WithOnError`, `WithLockTTL` e `WithTickInterval`.
- `Register(name, cronExpr string, fn func(context.Context) error) error`: registra função periódica.
- `RegisterJob(name, cronExpr string, q queue.Queue, job queue.Job) error`: registra disparo automático de `queue.Job`.
- `Tick(ctx context.Context) (TickReport, error)`: executa uma rodada de avaliação no minuto atual e retorna `TickReport` (`At`, `Evaluated`, `Matched`, `Executed`, `Skipped`, `Failed`).
- `Run(ctx context.Context) error`: executa o loop periódico e encerra com retorno `nil` ao cancelar `ctx`.

### Erros Sentinela

- `ErrInvalidCron`: expressão cron malformada ou fora dos limites.
- `ErrInvalidLockKey`: chave vazia informada ao `Locker`.
- `ErrNilStore`: `CacheLocker` configurado com `cache.Store` nulo.
- `ErrInvalidTask`: nome vazio ou callback nulo em `Register`.
- `ErrDuplicateTask`: nome de tarefa já registrado.
- `ErrNilQueue`: `RegisterJob` chamado com fila nula.
- `ErrTaskPanic`: panic capturado durante a execução de uma tarefa.
