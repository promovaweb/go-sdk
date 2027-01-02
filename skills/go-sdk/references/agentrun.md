# `agentrun`

Módulo independente (`github.com/promovaweb/go-sdk/runtime/agentrun`, Go 1.27, biblioteca padrão pura) para execução segura de processos e agentes CLI.

## API Principal

- **Especificação (`Spec`):** `Command`, `Args`, `Dir`, `Env`, `Timeout`, `IdleTimeout`, `OnStdout func(line string)`, `OnStderr func(line string)`, `MaxOutputBytes int64`.
- **Resultado (`Result`):** `ExitCode`, `Stdout`, `Stderr`, `StdoutTruncated`, `StderrTruncated`, `Duration`, `TimedOut`, `IdleTimedOut`, `Canceled`, `StartedAt`, `FinishedAt`.
- **Runner:** `agentrun.NewRunner(opts ...RunnerOption)` com `WithBackend(b)` e `WithMaxConcurrency(n)`.
- **Execução:** `r.Run(ctx, spec)` e `r.RunParallel(ctx, specs)` (preserva a ordem dos specs e agrega erros com `errors.Join`).

## Backends e Erros

- **`ExecBackend`:** implementação padrão sobre `os/exec` com leitura incremental linha a linha (`bufio.Reader`) e watchdog de `IdleTimeout`.
- **`FakeBackend`:** backend thread-safe para testes 100% offline (`Register`, `RegisterFunc`, `SetDefault`, `Calls`).
- **Erros sentinela:** `ErrEmptyCommand`, `ErrTimeout`, `ErrIdleTimeout`, `ErrCanceled`.
