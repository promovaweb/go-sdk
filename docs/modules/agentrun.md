# `runtime/agentrun` — Executor Headless de Processos e Agentes CLI

## Visão Geral e Casos de Uso

O pacote `runtime/agentrun` executa processos e agentes CLI de forma segura e controlada: streaming linha a linha em tempo real (`OnStdout`/`OnStderr`), limite de memória por fluxo (`MaxOutputBytes`), timeout total (`Timeout`), timeout de inatividade (`IdleTimeout`), cancelamento via `context.Context`, execução paralela limitada (`RunParallel`) e `FakeBackend` para testes offline. É **stdlib pura**.

- **Termfy Go**: orquestra agentes de código (`claude`, `codex`, `agy`, scripts locais) com feedback em tempo real e proteção contra travamento.
- **Full-Stack Go**: roda tarefas batch ou pipelines paralelos com limite de concorrência (`WithMaxConcurrency`).
- **Laravel Go**: abstrai execuções externas atrás da interface `Backend`, facilitando substituição por fakes em testes.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/runtime/agentrun
```

Zero dependências externas (apenas stdlib Go).

## Arquitetura e Segurança

- **Proteção contra consumo ilimitado de memória**: `limitedBuffer` retém no máximo `MaxOutputBytes` por fluxo (padrão `DefaultMaxOutputBytes = 10 MiB`) e sinaliza `StdoutTruncated` / `StderrTruncated`.
- **Dois níveis de timeout**: `Timeout` encerra processos que excedem a duração total (`ErrTimeout`); `IdleTimeout` encerra processos travados sem saída (`ErrIdleTimeout`).
- **Semáforo em `RunParallel`**: limita execuções simultâneas a `WithMaxConcurrency` (padrão `runtime.GOMAXPROCS(0)`), preserva a ordem dos resultados e agrega erros com `errors.Join`.
- **Validação de entrada**: `Spec.Command == ""` falha imediatamente com `ErrEmptyCommand` e `ExitCode: -1`.

## Exemplos Completos de Código em Go

### Exemplo 1: Executar comando com streaming e timeouts

```go
package main

import (
	"context"
	"fmt"
	"time"

	"github.com/promovaweb/go-sdk/runtime/agentrun"
)

func main() {
	runner := agentrun.NewRunner()
	res, err := runner.Run(context.Background(), agentrun.Spec{
		Command:        "echo",
		Args:           []string{"olá agentrun"},
		Timeout:        10 * time.Second,
		IdleTimeout:    5 * time.Second,
		MaxOutputBytes: 1 << 20,
		OnStdout: func(line string) {
			fmt.Println("stdout:", line)
		},
	})
	if err != nil {
		panic(err)
	}
	fmt.Printf("exit=%d dur=%s\n", res.ExitCode, res.Duration)
}
```

### Exemplo 2: Execução paralela controlada com `RunParallel`

```go
package main

import (
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/runtime/agentrun"
)

func main() {
	runner := agentrun.NewRunner(agentrun.WithMaxConcurrency(2))
	results, err := runner.RunParallel(context.Background(), []agentrun.Spec{
		{Command: "echo", Args: []string{"job-1"}},
		{Command: "echo", Args: []string{"job-2"}},
		{Command: "echo", Args: []string{"job-3"}},
	})
	if err != nil {
		panic(err)
	}
	for i, r := range results {
		fmt.Printf("job %d exit=%d\n", i+1, r.ExitCode)
	}
}
```

## Referência Completa da API

### Constantes e erros sentinela

- `DefaultMaxOutputBytes = 10 << 20` (10 MiB).
- `ErrEmptyCommand` — `Spec.Command` vazio.
- `ErrTimeout` — excedeu `Spec.Timeout` ou deadline do contexto.
- `ErrIdleTimeout` — processo sem saída além de `Spec.IdleTimeout`.
- `ErrCanceled` — execução cancelada pelo contexto.

### Tipos e opções

- `Spec`: `{Command, Args, Dir, Env, Timeout, IdleTimeout, OnStdout, OnStderr, MaxOutputBytes}`.
- `Result`: `{ExitCode, Stdout, Stderr, StdoutTruncated, StderrTruncated, Duration, TimedOut, IdleTimedOut, Canceled, StartedAt, FinishedAt}`.
- `Backend`: `Run(ctx context.Context, spec Spec) (Result, error)`.
- `RunnerOption`: `WithBackend(b Backend)`, `WithMaxConcurrency(n int)`.
- `Runner`: `NewRunner(opts...)`, `Run(ctx, spec)`, `RunParallel(ctx, specs)`.

## Testes Offline

```bash
cd runtime/agentrun && go test -race ./...
```

- Use `WithBackend(NewFakeBackend(...))` para simular stdout, stderr, exit codes, timeouts e cancelamentos sem disparar processos reais no SO.
