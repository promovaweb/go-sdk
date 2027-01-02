# `agentrun`: Executor Seguro de Processos e Agentes CLI

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/runtime/agentrun.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/runtime/agentrun)

O pacote `agentrun` fornece um executor seguro para processos e agentes CLI em Go 1.27, construído **exclusivamente com a biblioteca padrão do Go** (zero dependências externas).

Ele oferece streaming linha a linha em tempo real para `stdout` e `stderr`, controle de `Timeout` total, detecção de inatividade via `IdleTimeout`, cancelamento via `context.Context`, limite de memória (`MaxOutputBytes`) para evitar crescimento ilimitado de buffers, execução paralela com `MaxConcurrency` e um `FakeBackend` thread-safe para testes 100% offline.

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/runtime/agentrun
```

- **Módulo:** `github.com/promovaweb/go-sdk/runtime/agentrun`
- **Versão mínima do Go:** `go 1.27`
- **Dependências externas:** nenhuma (apenas biblioteca padrão do Go).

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

## Uso Básico

```go
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/promovaweb/go-sdk/runtime/agentrun"
)

func main() {
	runner := agentrun.NewRunner()

	res, err := runner.Run(context.Background(), agentrun.Spec{
		Command:        "go",
		Args:           []string{"version"},
		Timeout:        30 * time.Second,
		IdleTimeout:    10 * time.Second,
		MaxOutputBytes: 1 << 20, // 1 MiB por fluxo
		OnStdout: func(line string) {
			fmt.Println("[stdout]", line)
		},
		OnStderr: func(line string) {
			fmt.Println("[stderr]", line)
		},
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("exit=%d duracao=%s\n", res.ExitCode, res.Duration)
}
```

---

## Execução Paralela com Limite de Concorrência

```go
runner := agentrun.NewRunner(agentrun.WithMaxConcurrency(4))

specs := []agentrun.Spec{
	{Command: "agent-a", Args: []string{"--check"}, Timeout: 2 * time.Minute},
	{Command: "agent-b", Args: []string{"--check"}, Timeout: 2 * time.Minute},
}

results, err := runner.RunParallel(context.Background(), specs)
if err != nil {
	log.Printf("uma ou mais execuções falharam: %v", err)
}
for i, res := range results {
	fmt.Printf("[%d] exit=%d timedOut=%v\n", i, res.ExitCode, res.TimedOut)
}
```

---

## Testes Offline com `FakeBackend`

```go
fake := agentrun.NewFakeBackend()
fake.Register("meu-agente", agentrun.FakeResponse{
	ExitCode:    0,
	StdoutLines: []string{"passo 1", "concluído"},
})

runner := agentrun.NewRunner(agentrun.WithBackend(fake))
res, err := runner.Run(context.Background(), agentrun.Spec{Command: "meu-agente"})
```

---

## Referência da API

### Tipos Principais

- **`Spec`**: `Command`, `Args`, `Dir`, `Env`, `Timeout`, `IdleTimeout`, `OnStdout`, `OnStderr`, `MaxOutputBytes`.
- **`Result`**: `ExitCode`, `Stdout`, `Stderr`, `StdoutTruncated`, `StderrTruncated`, `Duration`, `TimedOut`, `IdleTimedOut`, `Canceled`, `StartedAt`, `FinishedAt`.
- **`Backend`**: interface injetável `Run(ctx context.Context, spec Spec) (Result, error)`.
- **`ExecBackend`**: implementação padrão sobre `os/exec` com streaming via `bufio.Reader` e watchdog de `IdleTimeout`.
- **`FakeBackend`**: implementação thread-safe para testes offline com `Register`, `RegisterFunc`, `SetDefault` e `Calls`.
- **`Runner`**: `NewRunner(opts...)`, `Run(ctx, spec)` e `RunParallel(ctx, specs)`.

### Opções e Erros Sentinela

- **`WithBackend(b Backend)`**: injeta o backend utilizado pelo `Runner`.
- **`WithMaxConcurrency(n int)`**: define o máximo de execuções simultâneas em `RunParallel`.
- **`ErrEmptyCommand`**: retornado quando `Spec.Command` está vazio.
- **`ErrTimeout`**: retornado quando `Spec.Timeout` ou o deadline do contexto é atingido.
- **`ErrIdleTimeout`**: retornado quando o processo excede `Spec.IdleTimeout` sem emitir saída.
- **`ErrCanceled`**: retornado quando o contexto chamador é cancelado.

---

## Licença

MIT. Consulte o arquivo `LICENSE` na raiz do repositório.

