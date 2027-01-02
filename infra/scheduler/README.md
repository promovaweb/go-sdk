# `scheduler`: Agendador Cron Distribuído sobre `cache` e `queue`

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/infra/scheduler.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/infra/scheduler)

O pacote `scheduler` oferece um agendador cron distribuído escrito em Go puro sobre os módulos `cache` e `queue`, com parser cron de 5 campos, suporte a fuso horário, lock anti-duplicidade por minuto, recuperação de panic e shutdown gracioso.

Ele permite agendar funções recorrentes ou despachar jobs diretamente em qualquer implementação de `queue.Queue`, evitando execuções duplicadas quando múltiplas réplicas compartilham o mesmo `cache.Store`.

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/scheduler
```

- **Módulo:** `github.com/promovaweb/go-sdk/infra/scheduler`
- **Versão mínima do Go:** `go 1.27`
- **Dependências:** apenas biblioteca padrão do Go, `github.com/promovaweb/go-sdk/infra/cache` e `github.com/promovaweb/go-sdk/infra/queue`.

---

<!-- apoio:inicio -->
<!-- markdownlint-capture -->
<!-- markdownlint-disable MD013 MD033 -->

## Apoio

Este projeto é aberto e gratuito. Obrigado às empresas que apoiam o trabalho da Promovaweb e ajudam a manter este repositório.

<table>
  <tr>
    <td width="50%" align="center" valign="top">
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk" rel="sponsored noopener"><img src="https://media.promovaweb.com/apoiadores/staycloud.png" alt="StayCloud: feche o notebook, seus agentes continuam no servidor. VPS em São Paulo, com acesso root e NVMe."></a><br><br>
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk" rel="sponsored noopener"><strong>StayCloud</strong></a><br>
      VPS no Brasil para aplicações e agentes de código.<br>
      <sub>Link de afiliado: a Promovaweb recebe comissão pelas contratações.</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk"><img src="https://media.promovaweb.com/apoiadores/orkesio.png" alt="Orkesio: uma chamada de API, mensagem entregue no WhatsApp. API de WhatsApp com suporte humano."></a><br><br>
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

## Uso Básico (Cron, Timezone e `CacheLocker`)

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

	sched := scheduler.New(
		scheduler.WithLocation(loc),
		scheduler.WithLocker(scheduler.CacheLocker(store)),
		scheduler.WithOnError(func(name string, err error) {
			log.Printf("erro na tarefa %s: %v", name, err)
		}),
	)

	if err := sched.Register("relatorio-matinal", scheduler.DailyAt(9, 0), func(ctx context.Context) error {
		fmt.Println("gerando relatório das 09:00 em America/Sao_Paulo")
		return nil
	}); err != nil {
		log.Fatal(err)
	}

	if err := sched.Register("limpeza-horaria", "@hourly", func(ctx context.Context) error {
		fmt.Println("executando limpeza horária")
		return nil
	}); err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := sched.Run(ctx); err != nil {
		log.Fatal(err)
	}
}
```

---

## Despacho de Jobs no `queue.Queue` com `RegisterJob`

```go
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/promovaweb/go-sdk/infra/cache"
	"github.com/promovaweb/go-sdk/infra/queue"
	"github.com/promovaweb/go-sdk/infra/scheduler"
)

func main() {
	now := time.Date(2027, 1, 1, 9, 0, 0, 0, time.UTC)
	store := cache.NewMemoryStore(cache.WithClock(func() time.Time { return now }))
	q := queue.NewMemoryQueue(queue.WithClock(func() time.Time { return now }))

	sched := scheduler.New(
		scheduler.WithClock(func() time.Time { return now }),
		scheduler.WithLocker(scheduler.CacheLocker(store)),
	)

	err := sched.RegisterJob("digest-semanal", scheduler.WeeklyOn(time.Friday, 9, 0), q, queue.Job{
		Type:        "email.digest",
		TenantID:    "acme",
		Payload:     json.RawMessage(`{"period":"weekly"}`),
		MaxAttempts: 3,
	})
	if err != nil {
		log.Fatal(err)
	}

	report, err := sched.Tick(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("executadas: %v | ignoradas: %v\n", report.Executed, report.Skipped)
}
```

---

## Referência da API

### Parser Cron e Helpers (`cron.go`)

- **`ParseCron(expr string) (*Schedule, error)`**: interpreta expressões cron de 5 campos (`minuto hora dia mes dia-da-semana`), com suporte a `*`, `*/n`, listas (`1,15`), intervalos (`1-5`) e atalhos `@hourly`, `@daily`, `@weekly`, `@monthly`.
- **`(*Schedule).Matches(t time.Time) bool`**: informa se o instante `t` (no próprio fuso horário de `t`) corresponde à expressão.
- **`(*Schedule).Next(after time.Time) time.Time`**: retorna o próximo instante estritamente posterior a `after` (preservando a `time.Location`) que satisfaz a agenda, ou `time.Time{}` se não houver ocorrência válida em até 8 anos.
- **`(*Schedule).String() string`**: retorna a expressão original utilizada na criação do `Schedule`.
- **Helpers de expressão:**
  - `EveryMinute() string`: retorna `"* * * * *"`.
  - `Hourly() string`: retorna `"0 * * * *"`.
  - `DailyAt(hour, minute int) string`: retorna `"<minute> <hour> * * *"`.
  - `WeeklyOn(weekday time.Weekday, hour, minute int) string`: retorna `"<minute> <hour> * * <weekday>"`.

### Lock Anti-Duplicidade (`locker.go`)

- **`Locker` (interface)**:
  - `Acquire(ctx context.Context, key string, ttl time.Duration) (bool, error)`: tenta reservar `key` pelo período `ttl`; retorna `(true, nil)` quando adquire o lock ou `(false, nil)` quando já está ativo.
- **`NewMemoryLocker(opts ...MemoryLockerOption) *MemoryLocker`**: cria um `Locker` thread-safe em memória.
  - `WithLockerClock(fn func() time.Time)`: injeta relógio determinístico para testes offline.
- **`CacheLocker(store cache.Store) Locker`**: adapta qualquer `cache.Store` (como `cache.MemoryStore` ou backends distribuídos) para coordenar locks entre múltiplas réplicas.

### Agendador (`scheduler.go`)

- **`New(opts ...Option) *Scheduler`**: cria um agendador com UTC, `MemoryLocker` interno, TTL de lock de 2 minutos e intervalo de tick de 1 segundo por padrão.
- **Opções (`Option`)**:
  - `WithClock(fn func() time.Time)`: injeta relógio determinístico (compartilhado com o `MemoryLocker` padrão quando `WithLocker` não é definido).
  - `WithLocation(loc *time.Location)`: define o fuso horário usado na avaliação cron e na chave do lock.
  - `WithLocker(l Locker)`: define o `Locker` anti-duplicidade.
  - `WithOnError(fn func(name string, err error))`: callback acionado em falhas, panics ou erros do locker.
  - `WithLockTTL(ttl time.Duration)`: ajusta o TTL das chaves de lock (padrão `2m`).
  - `WithTickInterval(d time.Duration)`: ajusta o intervalo do loop em `Run` (padrão `1s`).
- **Métodos**:
  - `Register(name, cronExpr string, fn func(context.Context) error) error`: cadastra uma tarefa nomeada.
  - `RegisterJob(name, cronExpr string, q queue.Queue, job queue.Job) error`: cadastra uma tarefa que enfileira uma cópia defensiva de `job` em `q` quando vencer.
  - `Tick(ctx context.Context) (TickReport, error)`: avalia as tarefas no minuto atual, adquire lock por `<name>:<YYYYMMDDHHMM>`, executa com recuperação de panic e retorna `TickReport`.
  - `Run(ctx context.Context) error`: executa o loop de avaliação com shutdown gracioso ao cancelar `ctx`.
- **Relatório (`TickReport` e `TaskError`)**:
  - `TickReport`: `At time.Time`, `Evaluated int`, `Matched int`, `Executed []string`, `Skipped []string`, `Failed []TaskError`.
  - `TaskError`: `Name string`, `Err error`.

### Erros Sentinela

- `ErrInvalidCron`: expressão cron inválida em `ParseCron`, `Register` ou `RegisterJob`.
- `ErrInvalidLockKey`: chave vazia em `Locker.Acquire`.
- `ErrNilStore`: `CacheLocker` usado com `cache.Store` nulo.
- `ErrInvalidTask`: nome vazio ou função nula em `Register`.
- `ErrDuplicateTask`: tentativa de registrar tarefa com nome já existente.
- `ErrNilQueue`: `RegisterJob` chamado com `queue.Queue` nula.
- `ErrTaskPanic`: erro envolvido quando uma tarefa dispara panic durante `Tick`.

---

## Licença

Licença MIT. Consulte o arquivo `LICENSE` na raiz do repositório.

