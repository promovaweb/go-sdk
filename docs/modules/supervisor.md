# `runtime/supervisor` — Supervisor de Serviços, Graceful Shutdown e FileLock Cross-Process

O módulo `github.com/promovaweb/go-sdk/runtime/supervisor` (pacote `supervisor`) coordena múltiplos serviços e workers de longa duração dentro de um único binário Go, combinando políticas de reinício, backoff exponencial com jitter, *circuit breaker*, recuperação de `panic`, encerramento gracioso em ordem reversa e lock exclusivo de instância única em disco (`FileLock`).

## Visão Geral

- **100% biblioteca padrão pura do Go (`go 1.27`)**: zero dependências externas, zero `replace` e zero CGO.
- **Isolamento de falhas e `panic`**: cada serviço roda em goroutine própria com `recover()`, convertendo pânicos em `*supervisor.PanicError` sem derrubar os demais subsistemas do processo.
- **Políticas de reinício flexíveis**: `RestartAlways`, `RestartOnFailure` (padrão) e `RestartNever`.
- **Backoff exponencial com jitter e *circuit breaker***: evita *tight loops* em quedas de rede ou banco e interrompe falhas permanentes com `ErrCircuitOpen`.
- **Shutdown determinístico em ordem reversa**: ao cancelar o `context.Context` raiz, os serviços param na ordem inversa em que foram registrados, respeitando `ShutdownTimeout`.
- **Saúde pronta para `/healthz` e `core/doctor`**: `HealthSnapshot()` retorna estado, contagem de reinícios, último erro, timestamps UTC e `Uptime` na ordem de registro.
- **Exclusão mútua cross-process (`FileLock`)**: `Acquire` / `TryAcquire` / `Release` com `syscall.Flock` (`LOCK_EX | LOCK_NB`) em Unix e gravação de PID + timestamp UTC no arquivo de lock.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/runtime/supervisor
```

## Ciclo de Vida dos Serviços (`ServiceState`)

Cada serviço registrado percorre estados explícitos inspecionáveis por `HealthSnapshot()` ou pelo callback `WithOnStateChange`:

| Estado | Constante | Significado |
| --- | --- | --- |
| `starting` | `StateStarting` | Serviço registrado aguardando início da execução. |
| `running` | `StateRunning` | Goroutine executando ativamente a `ServiceFunc`. |
| `restarting` | `StateRestarting` | Serviço falhou (ou encerrou sob `RestartAlways`) e aguarda o timer de backoff. |
| `stopped` | `StateStopped` | Serviço encerrou de forma limpa ou durante o *graceful shutdown*. |
| `failed` | `StateFailed` | Serviço terminou com erro sem permissão de novo reinício (ou com *circuit breaker* aberto). |

## Configuração do `Supervisor` e Registro de Serviços

```go
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/promovaweb/go-sdk/runtime/supervisor"
)

func main() {
	lock, err := supervisor.Acquire("/tmp/app-worker.lock")
	if err != nil {
		panic(err)
	}
	defer func() { _ = lock.Release() }()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	sup := supervisor.New(
		supervisor.WithShutdownTimeout(15 * time.Second),
	)

	// 1. Camada base registrada primeiro (encerra por último).
	_ = sup.Register("metrics-flusher", func(svcCtx context.Context) error {
		<-svcCtx.Done()
		return nil
	})

	// 2. Worker consumidor registrado depois (encerra primeiro).
	_ = sup.Register(
		"queue-worker",
		func(svcCtx context.Context) error {
			<-svcCtx.Done()
			return nil
		},
		supervisor.WithRestartPolicy(supervisor.RestartOnFailure),
		supervisor.WithBackoff(100*time.Millisecond, 5*time.Second),
		supervisor.WithCircuitBreaker(5, time.Minute),
		supervisor.WithOnStateChange(func(h supervisor.ServiceHealth) {
			fmt.Printf("service=%s state=%s restarts=%d\n", h.Name, h.State, h.Restarts)
		}),
	)

	if err := sup.Run(ctx); err != nil {
		panic(err)
	}
}
```

### Opções Globais (`Option`)

- `WithShutdownTimeout(timeout time.Duration)`: define o prazo total para o encerramento reverso de todos os serviços após `ctx.Done()` (padrão `15s`). Se estourar, `Run` cancela imediatamente quaisquer serviços restantes e retorna `ErrShutdownTimeout`.
- `WithClock(clock func() time.Time)`: injeta relógio determinístico para testes unitários de `Uptime`, timestamps e janela do *circuit breaker*.

### Opções por Serviço (`ServiceOption`)

- `WithRestartPolicy(policy RestartPolicy)`: escolhe entre `RestartOnFailure` (padrão), `RestartAlways` e `RestartNever`.
- `WithBackoff(min, max time.Duration)`: define atraso mínimo e máximo do backoff exponencial com jitter criptográfico.
- `WithCircuitBreaker(maxRestarts int, window time.Duration)`: interrompe reinícios com `ErrCircuitOpen` se o serviço ultrapassar `maxRestarts` dentro da janela deslizante `window`.
- `WithOnStateChange(fn func(ServiceHealth))`: recebe notificações síncronas fora do lock interno a cada mudança de estado.

## Lock de Instância Única (`FileLock`)

Binários locais ou embarcados que usam SQLite em modo WAL ou mantêm filas em disco não devem ter duas instâncias gravando simultaneamente no mesmo diretório:

- `Acquire(path)` e `TryAcquire(path)` criam o diretório pai automaticamente se necessário, adquirem lock exclusivo não bloqueante no descritor de arquivo e gravam JSON com `{"pid": <int>, "acquired_at": "<RFC3339 UTC>"}`.
- Caso outro processo (ou outro handle vivo no mesmo processo) detenha o lock, a chamada falha imediatamente com `ErrLockHeld` sem truncar nem sobrescrever os metadados do processo detentor.
- `Release()` desbloqueia o arquivo e fecha o descritor de forma idempotente.

## Erros Sentinela

- `ErrInvalidServiceName`: nome vazio ou em branco.
- `ErrNilServiceFunc`: função de serviço nula.
- `ErrDuplicateService`: serviço com o mesmo nome já registrado.
- `ErrAlreadyRunning`: chamada a `Register` ou `Run` enquanto `Run` está ativo.
- `ErrCircuitOpen`: *circuit breaker* aberto por excesso de reinícios na janela configurada.
- `ErrShutdownTimeout`: tempo limite de encerramento gracioso excedido.
- `ErrLockHeld`: arquivo de lock já adquirido por outra instância ativa.
- `ErrInvalidLockPath`: caminho de lock vazio.

## Testes

```bash
cd runtime/supervisor
GOWORK=off go vet ./...
GOWORK=off go test -race -v ./...
```
