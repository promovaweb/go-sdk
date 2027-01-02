# `scheduler`: Agendador Cron Distribuído com Histórico, Retries e Controle Operacional

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/infra/scheduler.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/infra/scheduler)

O pacote `scheduler` oferece um agendador cron distribuído escrito em Go puro sobre os módulos `cache` e `queue`, com parser cron de 5 campos, fuso horário, lock anti-duplicidade por minuto, histórico de execuções (memória e SQL), retries por tarefa, controle operacional (`PauseTask`, `ResumeTask`, `TriggerNow`), métricas (`TaskStats`) e notificações de falha e recuperação.

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/scheduler
```

- **Módulo:** `github.com/promovaweb/go-sdk/infra/scheduler`
- **Versão mínima do Go:** `go 1.27`
- **Dependências:** biblioteca padrão do Go, `github.com/promovaweb/go-sdk/infra/cache` e `github.com/promovaweb/go-sdk/infra/queue`.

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

## Uso Básico (Cron, Timezone, Retries e Notificações)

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
		scheduler.WithNotifier(func(ctx context.Context, ev scheduler.NotificationEvent) {
			log.Printf("[%s] tarefa=%s status=%s", ev.Type, ev.TaskName, ev.Record.Status)
		}),
	)

	if err := sched.Register(
		"relatorio-matinal",
		scheduler.DailyAt(9, 0),
		func(ctx context.Context) error {
			fmt.Println("gerando relatório das 09:00 em America/Sao_Paulo")
			return nil
		},
		scheduler.WithMaxRetries(2),
		scheduler.WithRetryDelay(5*time.Second),
	); err != nil {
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

## Histórico SQL, Controle Operacional e `queue.Queue`

```go
sqlStore, err := scheduler.NewSQLExecutionStore(db,
	scheduler.WithPlaceholderStyle(scheduler.PlaceholderDollar),
)
if err != nil {
	log.Fatal(err)
}

sched := scheduler.New(
	scheduler.WithExecutionStore(sqlStore),
	scheduler.WithLocker(scheduler.CacheLocker(cacheStore)),
)

_ = sched.RegisterJob("digest-semanal", scheduler.WeeklyOn(time.Friday, 9, 0), q, queue.Job{
	Type:        "email.digest",
	TenantID:    "acme",
	Payload:     json.RawMessage(`{"period":"weekly"}`),
	MaxAttempts: 3,
})

// Controle operacional em tempo de execução:
_ = sched.PauseTask("digest-semanal")
rec, _ := sched.TriggerNow(ctx, "digest-semanal")
_ = sched.ResumeTask("digest-semanal")

tasks := sched.ListTasks()
runs, _ := sched.ListRuns(ctx, scheduler.RunFilter{TaskName: "digest-semanal", Limit: 10})
stats, _ := sched.GetTaskStats(ctx, "digest-semanal")
fmt.Println(rec.Status, len(tasks), len(runs), stats.SuccessRate)
```

---

## Referência da API

### Parser Cron e Helpers (`cron.go`)

- **`ParseCron(expr string) (*Schedule, error)`**: interpreta expressões cron de 5 campos (`minuto hora dia mes dia-da-semana`), com suporte a `*`, `*/n`, listas (`1,15`), intervalos (`1-5`) e atalhos `@hourly`, `@daily`, `@weekly`, `@monthly`.
- **`(*Schedule).Matches(t time.Time) bool`**: informa se o instante `t` corresponde à expressão.
- **`(*Schedule).Next(after time.Time) time.Time`**: retorna o próximo instante estritamente posterior a `after`.
- **Helpers:** `EveryMinute()`, `Hourly()`, `DailyAt(hour, minute int)`, `WeeklyOn(weekday time.Weekday, hour, minute int)`.

### Lock Anti-Duplicidade (`locker.go`)

- **`Locker` (interface)**: `Acquire(ctx context.Context, key string, ttl time.Duration) (bool, error)`.
- **`NewMemoryLocker(opts ...MemoryLockerOption) *MemoryLocker`**: lock thread-safe em memória (com `WithLockerClock`).
- **`CacheLocker(store cache.Store) Locker`**: adapta qualquer `cache.Store` para coordenar locks entre réplicas.

### Histórico de Execuções e Migrations (`history.go`, `migrations.go`)

- **`ExecutionRecord`**: `RunID`, `TaskName`, `Expression`, `Status` (`running`, `succeeded`, `failed`, `panicked`, `skipped`), `StartedAt`, `FinishedAt`, `Duration`, `Attempt`, `Error`, `Output`, `NextRunAt`.
- **`ExecutionStore` (interface)**: `Save`, `Get`, `List`, `Stats`.
- **`NewMemoryExecutionStore() *MemoryExecutionStore`**: implementação thread-safe em memória (padrão do `Scheduler`).
- **`NewSQLExecutionStore(db *sql.DB, opts ...SQLStoreOption) (*SQLExecutionStore, error)`**: persistência sobre `database/sql` sem CGO, com `WithTableName` e `WithPlaceholderStyle` (`PlaceholderQuestion` ou `PlaceholderDollar`).
- **`Migrations() fs.FS`**: expõe os arquivos SQL embutidos (`0001_create_scheduler_tables.sql`) via `//go:embed`.
- **`TaskInfo`** e **`TaskStats`**: resumo de tarefas registradas e métricas agregadas (`TotalRuns`, `Succeeded`, `Failed`, `Panicked`, `SuccessRate`, `AvgDuration`, `MaxDuration`, `LastError`).

### Agendador e Controle Operacional (`scheduler.go`)

- **Opções (`Option`)**: `WithClock`, `WithLocation`, `WithLocker`, `WithOnError`, `WithLockTTL`, `WithTickInterval`, `WithExecutionStore`, `WithNotifier`, `WithNotifyOnSuccess`.
- **Opções por tarefa (`TaskOption`)**: `WithMaxRetries(n int)`, `WithRetryDelay(d time.Duration)`.
- **Notificações (`NotificationEvent`)**: dispara `NotifyFailure` em falha/panic, `NotifyRecovery` quando volta a ter sucesso após falha, e `NotifySuccess` opcionalmente com `WithNotifyOnSuccess(true)`.
- **Métodos**:
  - `Register(name, cronExpr string, fn func(context.Context) error, opts ...TaskOption) error`
  - `RegisterJob(name, cronExpr string, q queue.Queue, job queue.Job, opts ...TaskOption) error`
  - `Tick(ctx context.Context) (TickReport, error)` e `Run(ctx context.Context) error`
  - `ListTasks() []TaskInfo`, `ListRuns(ctx, RunFilter) ([]ExecutionRecord, error)`, `GetTaskStats(ctx, taskName) (TaskStats, error)`
  - `PauseTask(name string) error`, `ResumeTask(name string) error`, `TriggerNow(ctx, name) (ExecutionRecord, error)`

### Erros Sentinela

- `ErrInvalidCron`, `ErrInvalidLockKey`, `ErrNilStore`, `ErrInvalidTask`, `ErrDuplicateTask`, `ErrNilQueue`, `ErrTaskPanic`, `ErrRunNotFound`, `ErrTaskNotFound`, `ErrNilDB`, `ErrInvalidTableName`.

---


---

## Guia de Integração e Boas Práticas

O módulo `infra/scheduler` (`github.com/promovaweb/go-sdk/infra/scheduler`) segue os padrões do Promovaweb Go SDK para facilitar adoção incremental, testes offline e baixo acoplamento entre camadas.

### Operação em Produção

- **Propagação de contexto:** passe sempre um `context.Context` com timeout ou cancelamento explícito nas chamadas de I/O, rede ou subprocessos.
- **Isolamento de credenciais:** carregue tokens, chaves e DSNs de variáveis de ambiente ou cofre de segredos; nunca versione credenciais no repositório.
- **Validação na inicialização:** valide configurações e dependências logo no bootstrap da aplicação para falhar rápido antes de aceitar tráfego.
- **Observabilidade:** registre erros com `fmt.Errorf("...: %w", err)` preservando erros sentinela para checagens com `errors.Is` e `errors.As`.
- **Testes determinísticos:** execute `go vet ./...` e `go test -race ./...` em CI sem depender de serviços externos.

### Resumo de Símbolos Exportados (Extraído do Código)

- **Tipos e interfaces:** `Schedule`, `RunStatus`, `ExecutionRecord`, `RunFilter`, `TaskInfo`, `TaskStats`, `NotificationType`, `NotificationEvent`, `ExecutionStore`, `MemoryExecutionStore`, `PlaceholderStyle`, `SQLStoreOption`, `SQLExecutionStore`, `Locker`, `MemoryLockerOption`, `MemoryLocker`, `Option`, `TaskOption`.
- **Opções `With*`:** `WithTableName`, `WithPlaceholderStyle`, `WithLockerClock`, `WithClock`, `WithLocation`, `WithLocker`, `WithOnError`, `WithLockTTL`, `WithTickInterval`, `WithExecutionStore`, `WithNotifier`, `WithNotifyOnSuccess`, `WithMaxRetries`, `WithRetryDelay`.
- **Construtores e funções:** `EveryMinute`, `Hourly`, `DailyAt`, `WeeklyOn`, `ParseCron`, `NewMemoryExecutionStore`, `NewSQLExecutionStore`, `NewMemoryLocker`, `CacheLocker`, `Migrations`, `New`.
- **Métodos principais:** `String`, `Matches`, `Next`, `Save`, `Get`, `List`, `Stats`, `Acquire`, `Register`, `RegisterJob`, `PauseTask`, `ResumeTask`, `ListTasks`, `ListRuns`, `GetTaskStats`, `TriggerNow`.
- **Erros sentinela:** `ErrInvalidCron`.

### Checklist de Adoção

1. Adicione o módulo com `go get github.com/promovaweb/go-sdk/infra/scheduler`.
2. Defina limites de timeout e retry compatíveis com o SLA do serviço consumidor.
3. Aplique as migrations SQL embutidas via `Migrations()` antes de iniciar os workers.
4. Cubra o caminho feliz e o tratamento de erros com testes offline usando `GOWORK=off go test -race ./...`.

### Comandos Úteis de Verificação

```bash
cd infra/scheduler && GOWORK=off go vet ./...
cd infra/scheduler && GOWORK=off go test -race -count=1 ./...
```

### Compatibilidade com Outros Módulos do SDK

- Integra-se naturalmente com `core/doctor` para verificações de saúde no startup.
- Pode ser combinado com `runtime/events` e `infra/notify` para alertas e auditoria de falhas operacionais.
- Mantém compatibilidade com execução isolada (`GOWORK=off`) e em workspace Go (`go.work`).

---

## Licença

MIT
