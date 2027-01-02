# Referência: `runtime/supervisor`

Módulo isolado `github.com/promovaweb/go-sdk/runtime/supervisor` (pacote `supervisor`) em biblioteca padrão pura do Go (`go 1.27`, zero dependências externas e zero CGO). Orquestra serviços e workers concorrentes de longa duração no mesmo binário com políticas de reinício, backoff exponencial com jitter, *circuit breaker*, recuperação de `panic`, *graceful shutdown* em ordem reversa e `FileLock` cross-process.

## Quando usar

- Executar HTTP server, consumidores de fila, agendadores, hubs SSE/WebSocket e loops de manutenção no mesmo processo Go.
- Isolar `panic` em workers individuais sem derrubar o binário inteiro.
- Garantir encerramento ordenado em `SIGINT`/`SIGTERM` (drenar entradas HTTP/workers antes de fechar barramentos e stores).
- Expor saúde individual por subsistema (`HealthSnapshot()`) em `/healthz` ou diagnósticos de `core/doctor`.
- Impedir que duas instâncias do mesmo binário abram simultaneamente um banco SQLite local ou diretório de estado (`FileLock`).

## Tipos e Constantes Principais

- `ServiceFunc`: `func(ctx context.Context) error` (deve observar `<-ctx.Done()` para suportar shutdown gracioso).
- `RestartPolicy`:
  - `RestartOnFailure` (`"on_failure"`, padrão): reinicia somente em erro não nulo ou `panic`.
  - `RestartAlways` (`"always"`): reinicia sempre que retornar (inclusive `nil`), salvo em shutdown.
  - `RestartNever` (`"never"`): executa apenas uma vez, sem reinício.
- `ServiceState`: `StateStarting` (`"starting"`), `StateRunning` (`"running"`), `StateRestarting` (`"restarting"`), `StateStopped` (`"stopped"`), `StateFailed` (`"failed"`).
- `ServiceHealth`: `{Name, State, Restarts, LastError, StartedAt, UpdatedAt, Uptime}`.
- `PanicError`: `{Service string, Value any, Stack []byte}` (inspecionável via `errors.As`).
- `FileLock` e `LockMetadata`: `{PID int, AcquiredAt time.Time}`.

## API do `Supervisor`

```go
sup := supervisor.New(
	supervisor.WithShutdownTimeout(15 * time.Second),
	supervisor.WithClock(time.Now), // opcional, útil em testes
)

err := sup.Register(
	"queue-worker",
	func(ctx context.Context) error {
		<-ctx.Done()
		return nil
	},
	supervisor.WithRestartPolicy(supervisor.RestartOnFailure),
	supervisor.WithBackoff(100*time.Millisecond, 10*time.Second),
	supervisor.WithCircuitBreaker(5, time.Minute),
	supervisor.WithOnStateChange(func(h supervisor.ServiceHealth) {}),
)

snapshot := sup.HealthSnapshot() // ordenado na sequência exata de Register
runErr := sup.Run(ctx)           // encerra serviços na ordem REVERSA de Register quando ctx cancela
```

### Regra de Ordem de Registro vs. Shutdown

Registre dependências base primeiro e bordas de entrada por último:

1. `Register("event-bus", ...)` — inicia junto, encerra **por último**.
2. `Register("worker", ...)` — encerra no meio.
3. `Register("http-server", ...)` — encerra **primeiro** ao receber `ctx.Done()`.

## API do `FileLock` Cross-Process

```go
lock, err := supervisor.Acquire("/var/lib/meuapp/instance.lock")
if errors.Is(err, supervisor.ErrLockHeld) {
	// outra instância ativa já detém o lock
}
defer func() { _ = lock.Release() }()
```

- `Acquire(path)` e `TryAcquire(path)` são não bloqueantes (`syscall.Flock` com `LOCK_EX | LOCK_NB` em Unix) e gravam JSON com `pid` e `acquired_at` (UTC) no arquivo.
- `lock.Path()`, `lock.PID()`, `lock.AcquiredAt()` expõem os metadados adquiridos.
- `lock.Release()` é seguro e idempotente.

## Erros Sentinela

- `ErrInvalidServiceName` — nome vazio ou apenas espaços.
- `ErrNilServiceFunc` — `ServiceFunc` nula em `Register`.
- `ErrDuplicateService` — nome duplicado no mesmo `Supervisor`.
- `ErrAlreadyRunning` — chamada a `Register` ou `Run` com o supervisor já rodando.
- `ErrCircuitOpen` — limite `WithCircuitBreaker(maxRestarts, window)` excedido.
- `ErrShutdownTimeout` — serviços não pararam dentro de `WithShutdownTimeout`.
- `ErrLockHeld` — arquivo de lock ocupado por outro processo ou handle ativo.
- `ErrInvalidLockPath` — caminho vazio em `Acquire` / `TryAcquire`.

## Integração com `/healthz` e `signal.NotifyContext`

```go
ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
defer stop()

http.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
	snaps := sup.HealthSnapshot()
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(snaps)
})
```

- `HealthSnapshot()` é seguro para leitura concorrente por múltiplas goroutines (`sync.RWMutex`).
- Callbacks `WithOnStateChange` rodam fora do mutex interno, evitando deadlocks caso consultem `HealthSnapshot()`.

## Validação Offline

```bash
cd runtime/supervisor
GOWORK=off go vet ./...
GOWORK=off go test -race -v ./...
```
