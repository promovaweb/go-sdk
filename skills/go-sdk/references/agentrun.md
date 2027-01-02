# `runtime/agentrun` — Executor Headless de Processos e Agentes CLI

Módulo independente (`stdlib` pura, zero dependências externas) para executar processos e agentes CLI com streaming linha a linha em tempo real, controle de `Timeout` e `IdleTimeout`, limite de memória por fluxo (`MaxOutputBytes`), cancelamento via `context.Context` e execução paralela limitada (`RunParallel`).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/runtime/agentrun
```

## Quando usar e integrações

- **Quando usar**: orquestrar agentes de código CLI, scripts locais, builds ou pipelines batch com proteção contra travamentos, estouro de memória e processos órfãos.
- **Integrações recomendadas**:
  - `infra/tempdir` para criar diretórios de trabalho isolados com limpeza automática (`Spec.Dir`).
  - `infra/tools` para verificar disponibilidade de binários no startup antes de invocar comandos externos.
  - `ai/agents` para expor execuções supervisionadas como ferramentas de um agente de IA.

## Exemplo completo de uso

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/promovaweb/go-sdk/runtime/agentrun"
)

func main() {
	ctx := context.Background()
	runner := agentrun.NewRunner(
		agentrun.WithMaxConcurrency(2),
	)

	res, err := runner.Run(ctx, agentrun.Spec{
		Command:        "echo",
		Args:           []string{"olá agentrun"},
		Dir:            ".",
		Env:            []string{"APP_ENV=prod"},
		Timeout:        30 * time.Second,
		IdleTimeout:    5 * time.Second,
		MaxOutputBytes: 1 << 20,
		OnStdout: func(line string) {
			fmt.Println("stdout:", line)
		},
		OnStderr: func(line string) {
			fmt.Println("stderr:", line)
		},
	})
	if err != nil {
		switch {
		case errors.Is(err, agentrun.ErrTimeout):
			log.Printf("timeout total atingido (exit=%d)", res.ExitCode)
		case errors.Is(err, agentrun.ErrIdleTimeout):
			log.Printf("processo inativo (exit=%d)", res.ExitCode)
		case errors.Is(err, agentrun.ErrCanceled):
			log.Printf("execução cancelada")
		default:
			log.Fatal(err)
		}
		return
	}

	fmt.Printf("exit=%d dur=%s truncated=%v\n",
		res.ExitCode, res.Duration, res.StdoutTruncated || res.StderrTruncated)

	results, err := runner.RunParallel(ctx, []agentrun.Spec{
		{Command: "echo", Args: []string{"job-1"}},
		{Command: "echo", Args: []string{"job-2"}},
		{Command: "echo", Args: []string{"job-3"}},
	})
	if err != nil {
		log.Printf("erros agregados: %v", err)
	}
	for i, r := range results {
		fmt.Printf("job %d: exit=%d stdout=%q\n", i+1, r.ExitCode, r.Stdout)
	}
}
```

## Referência da API

### Constantes e erros sentinela

- `DefaultMaxOutputBytes int64 = 10 << 20` (10 MiB por fluxo).
- `ErrEmptyCommand` — `Spec.Command` vazio (`ExitCode: -1`).
- `ErrTimeout` — excedeu `Spec.Timeout` ou deadline do `context.Context`.
- `ErrIdleTimeout` — sem novas linhas em stdout/stderr além de `Spec.IdleTimeout`.
- `ErrCanceled` — execução cancelada pelo contexto chamador.

### Tipos principais

- `Spec`: `Command`, `Args`, `Dir`, `Env`, `Timeout`, `IdleTimeout`, `OnStdout func(line string)`, `OnStderr func(line string)`, `MaxOutputBytes int64`.
- `Result`: `ExitCode`, `Stdout`, `Stderr`, `StdoutTruncated`, `StderrTruncated`, `Duration`, `TimedOut`, `IdleTimedOut`, `Canceled`, `StartedAt`, `FinishedAt`.
- `Backend`: interface com `Run(ctx context.Context, spec Spec) (Result, error)`.

### Runner e opções `With*`

- `NewRunner(opts ...RunnerOption) *Runner` — usa `NewExecBackend()` e `runtime.GOMAXPROCS(0)` por padrão.
- `WithBackend(b Backend)` — injeta backend customizado (ex.: `NewFakeBackend()`).
- `WithMaxConcurrency(n int)` — define o limite de execuções simultâneas em `RunParallel`.
- `(r *Runner) Run(ctx context.Context, spec Spec) (Result, error)`
- `(r *Runner) RunParallel(ctx context.Context, specs []Spec) ([]Result, error)` — preserva a ordem dos specs e agrega erros via `errors.Join`.

### Backends

- `NewExecBackend()` — implementação padrão sobre `os/exec` com leitura incremental linha a linha (`bufio.Reader`) e watchdog de `IdleTimeout`.
- `NewFakeBackend()` — backend thread-safe para testes 100% offline (`Register`, `RegisterFunc`, `SetDefault`, `Calls`).

## Links

- README: https://github.com/promovaweb/go-sdk/blob/main/runtime/agentrun/README.md
- Guia completo: https://github.com/promovaweb/go-sdk/blob/main/docs/modules/agentrun.md
