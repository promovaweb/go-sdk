# Módulo `agentrun`

O módulo `github.com/promovaweb/go-sdk/runtime/agentrun` oferece um executor seguro de processos e agentes CLI sobre `os/exec`, construído apenas com a biblioteca padrão do Go 1.27.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/runtime/agentrun
```

- **Import path:** `github.com/promovaweb/go-sdk/runtime/agentrun`
- **Go:** `1.27+`
- **Dependências externas:** nenhuma (biblioteca padrão pura do Go).

## Recursos Principais

- **Streaming linha a linha:** callbacks `OnStdout` e `OnStderr` recebem cada linha em tempo real sem depender de buffers ilimitados.
- **Proteção de memória:** `MaxOutputBytes` (padrão `DefaultMaxOutputBytes` de 10 MiB por fluxo) limita o volume retido em `Result.Stdout` e `Result.Stderr`, sinalizando truncamento em `StdoutTruncated` e `StderrTruncated`.
- **Controle de tempo e inatividade:** `Timeout` limita o tempo total e `IdleTimeout` encerra processos travados sem saída.
- **Cancelamento cooperativo:** respeita `context.Context` e diferencia `TimedOut`, `IdleTimedOut` e `Canceled`.
- **Execução paralela limitada:** `RunParallel` preserva a ordem dos `Spec`s de entrada e limita a concorrência com `WithMaxConcurrency`.
- **Testabilidade offline:** interface `Backend` injetável com `ExecBackend` padrão e `FakeBackend` thread-safe.

## Exemplo Prático

```go
package main

import (
	"context"
	"fmt"
	"time"

	"github.com/promovaweb/go-sdk/runtime/agentrun"
)

func runAgents(ctx context.Context) error {
	runner := agentrun.NewRunner(agentrun.WithMaxConcurrency(2))

	results, err := runner.RunParallel(ctx, []agentrun.Spec{
		{
			Command:        "go",
			Args:           []string{"test", "./..."},
			Timeout:        2 * time.Minute,
			IdleTimeout:    30 * time.Second,
			MaxOutputBytes: 2 << 20,
			OnStdout: func(line string) {
				fmt.Println(line)
			},
		},
	})
	if err != nil {
		return err
	}
	fmt.Printf("exit=%d duracao=%s\n", results[0].ExitCode, results[0].Duration)
	return nil
}
```
