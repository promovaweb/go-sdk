# `jobs`: Dispatch Tipado, Chains e Batches sobre `queue`

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/jobs.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/infra/jobs)

O pacote `jobs` adiciona ergonomia de alto nível sobre qualquer implementação de `queue.Queue`, oferecendo dispatch fluente com payloads tipados em JSON, propagação automática de tenant via `tenant.FromContext`, execução sequencial com `Chain` e rastreamento de lotes com `Batch` (`Then`, `Catch` e `Finally`), escrito exclusivamente com a biblioteca padrão do Go além de `queue` e `tenant`.

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/jobs
```

- **Módulo:** `github.com/promovaweb/go-sdk/infra/jobs`
- **Versão mínima do Go:** `go 1.27`
- **Dependências:** `github.com/promovaweb/go-sdk/infra/queue` e `github.com/promovaweb/go-sdk/core/tenant` (biblioteca padrão pura do Go).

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

## Uso Básico: `Dispatch` e `Register[T]`

```go
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/promovaweb/go-sdk/infra/jobs"
	"github.com/promovaweb/go-sdk/infra/queue"
	"github.com/promovaweb/go-sdk/core/tenant"
)

type WelcomeEmail struct {
	To      string `json:"to"`
	Subject string `json:"subject"`
}

func (WelcomeEmail) JobType() string { return "email.welcome" }

func main() {
	q := queue.NewMemoryQueue()
	dispatcher := jobs.NewDispatcher(q)

	pool := queue.NewWorkerPool(
		q,
		queue.WithConcurrency(4),
		queue.WithPollInterval(25*time.Millisecond),
	)

	if err := jobs.Register(pool, "email.welcome", func(ctx context.Context, j WelcomeEmail) error {
		tenantID, _ := tenant.FromContext(ctx)
		fmt.Printf("[tenant=%s] enviando para %s: %s\n", tenantID, j.To, j.Subject)
		return nil
	}); err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()

	dispatchCtx := tenant.MustWithTenant(ctx, "acme")
	_, err := dispatcher.
		Dispatch(dispatchCtx, WelcomeEmail{
			To:      "ana@acme.com",
			Subject: "Bem-vinda",
		}).
		OnQueue("emails").
		Delay(10 * time.Millisecond).
		MaxAttempts(3).
		WithMetadata("trace_id", "trc_01").
		Send()
	if err != nil {
		log.Fatal(err)
	}

	if err := pool.Run(ctx); err != nil {
		log.Fatal(err)
	}
}
```

---

## Execução Sequencial com `Chain`

```go
package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/promovaweb/go-sdk/infra/jobs"
)

type StepJob struct {
	Name string `json:"name"`
	Fail bool   `json:"fail,omitempty"`
}

func (StepJob) JobType() string { return "pipeline.step" }

func main() {
	chain := jobs.NewChain(
		StepJob{Name: "validar-pedido"},
		StepJob{Name: "cobrar-cartao", Fail: true},
		StepJob{Name: "emitir-nota"},
	).OnFailure(func(stepIndex int, err error) {
		fmt.Printf("chain abortada no passo %d: %v\n", stepIndex, err)
	})

	_ = chain.Run(context.Background(), func(ctx context.Context, j jobs.Job) error {
		step := j.(StepJob)
		if step.Fail {
			return errors.New("pagamento recusado")
		}
		fmt.Printf("passo concluído: %s\n", step.Name)
		return nil
	})
}
```

---

## Lotes Rastreados com `Batch` (`Then`, `Catch` e `Finally`)

```go
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/promovaweb/go-sdk/infra/jobs"
	"github.com/promovaweb/go-sdk/infra/queue"
)

type InvoiceJob struct {
	Number int `json:"number"`
}

func (InvoiceJob) JobType() string { return "invoice.issue" }

func main() {
	q := queue.NewMemoryQueue()
	dispatcher := jobs.NewDispatcher(q)

	batch, err := dispatcher.NewBatch(
		"faturamento-mensal",
		InvoiceJob{Number: 101},
		InvoiceJob{Number: 102},
		InvoiceJob{Number: 103},
	).
		AllowFailures().
		MaxAttempts(2).
		Then(func(state jobs.BatchState) {
			fmt.Printf("lote %s concluído com sucesso (%d jobs)\n", state.Name, state.Processed)
		}).
		Catch(func(state jobs.BatchState, err error) {
			fmt.Printf("primeira falha no lote %s: %v\n", state.Name, err)
		}).
		Finally(func(state jobs.BatchState) {
			fmt.Printf("lote finalizado: ok=%d falhas=%d\n", state.Processed, state.Failed)
		}).
		Dispatch(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	pool := queue.NewWorkerPool(
		q,
		queue.WithConcurrency(3),
		queue.WithPollInterval(10*time.Millisecond),
		queue.WithOnComplete(func(j queue.Job) {
			batch.OnJobComplete(context.Background(), j)
		}),
		queue.WithOnError(func(j queue.Job, err error) {
			batch.OnJobError(context.Background(), j, err)
		}),
	)

	if err := jobs.Register(pool, "invoice.issue", func(ctx context.Context, inv InvoiceJob) error {
		fmt.Printf("emitindo fatura #%d\n", inv.Number)
		return nil
	}); err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	_ = pool.Run(ctx)
}
```

---

## Referência da API

### Contrato e Dispatcher

- **`Job` (interface)**
  - `JobType() string`: identifica o tipo do job gravado em `queue.Job.Type`.
- **`NewDispatcher(q queue.Queue, opts ...DispatcherOption) *Dispatcher`**
  - Opções: `WithClock(fn func() time.Time)`, `WithDefaultQueueName(name string)`, `WithNamedQueue(name string, q queue.Queue)` e `WithBatchStore(store BatchStore)`.
  - `Dispatch(ctx context.Context, job Job) *PendingDispatch`: inicia o builder fluente de enfileiramento.
  - `NewBatch(name string, jobs ...Job) *BatchBuilder`: cria um `BatchBuilder` vinculado ao dispatcher e ao seu `BatchStore`.
  - `BatchStore() BatchStore`: retorna o `BatchStore` configurado (ou inicializa um `MemoryBatchStore`).
  - `Queue(name string) queue.Queue`: resolve a fila nomeada ou retorna a fila padrão.
- **`PendingDispatch`**
  - `OnQueue(name string) *PendingDispatch`: define o nome lógico da fila (gravado em `Metadata[MetaQueue]` e roteado se registrado em `WithNamedQueue`).
  - `Delay(d time.Duration) *PendingDispatch`: agenda `RunAt` com base no relógio do dispatcher.
  - `MaxAttempts(n int) *PendingDispatch`: define o limite de tentativas do job.
  - `WithMetadata(k, v string) *PendingDispatch`: adiciona metadados ao `queue.Job`.
  - `WithTenant(tenantID string) *PendingDispatch`: define o tenant explicitamente (quando omitido, propaga `tenant.FromContext(ctx)` automaticamente).
  - `Send() (queue.Job, error)`: serializa o job em JSON e chama `Enqueue` na fila alvo.
- **`Register[T Job](pool *queue.WorkerPool, jobType string, fn func(context.Context, T) error) error`**
  - Registra um handler tipado no `queue.WorkerPool`, decodifica `queue.Job.Payload` em `T` e propaga `queue.Job.TenantID` para `ctx` quando presente.

### Chains

- **`NewChain(jobs ...Job) *Chain`**: cria uma cadeia com ordem estrita de execução.
- **Configuração fluente**: `OnFailure(fn ChainFailureFunc)`, `OnQueue(name string)`, `MaxAttempts(n int)` e `WithMetadata(k, v string)`.
- **Execução e despacho**:
  - `Run(ctx context.Context, runner ChainRunner) error`: executa cada job em sequência; se o passo `i` falhar, aborta os próximos e aciona `OnFailure(i, err)`.
  - `Dispatch(ctx context.Context, dispatcher *Dispatcher) ([]queue.Job, error)`: enfileira os jobs em sequência com `MetaChainID` e `MetaChainStep`, abortando em caso de erro.
- **Inspeção**: `ID() string` e `Jobs() []Job`.

### Batches e Armazenamento

- **`BatchState`**
  - Campos: `ID`, `Name`, `Total`, `Processed`, `Failed`, `Cancelled`, `CreatedAt`, `FinishedAt *time.Time`, `Errors []string`.
  - Métodos auxiliares: `Clone() BatchState`, `Pending() int`, `Finished() bool`, `HasFailures() bool`.
- **`BatchStore` (interface)**: `Create`, `Get` e `Update`.
- **`MemoryBatchStore`**: implementação thread-safe em memória criada via `NewMemoryBatchStore()`.
- **`BatchBuilder`**
  - Criado por `NewBatch(name string, jobs ...Job)` ou `dispatcher.NewBatch(name, jobs...)`.
  - Métodos fluentes: `WithDispatcher`, `WithQueue`, `WithStore`, `WithClock`, `AllowFailures`, `OnQueue`, `Delay`, `MaxAttempts`, `WithMetadata`, `Then`, `Catch`, `Finally` e `Dispatch(ctx)`.
- **`Batch`**
  - `ID() string`, `Jobs() []queue.Job`, `State(ctx) (BatchState, error)`.
  - `RecordSuccess(ctx) (BatchState, error)`: contabiliza sucesso e aciona `Then` e `Finally` ao concluir o último job sem falhas.
  - `RecordFailure(ctx, err) (BatchState, error)`: contabiliza falha, registra erro, aciona `Catch` no primeiro erro e `Finally` ao encerrar o lote.
  - `Cancel(ctx) (BatchState, error)`: cancela o lote e aciona `Finally`.
  - `OnJobComplete(ctx, job)` e `OnJobError(ctx, job, err)`: adaptadores para os callbacks do `queue.WorkerPool`.
  - `BatchIDFromJob(job queue.Job) string`: extrai `MetaBatchID` dos metadados do job.

### Constantes de Metadados e Erros Sentinela

- **Metadados**: `MetaQueue`, `MetaBatchID`, `MetaChainID`, `MetaChainStep`.
- **Erros**: `ErrNilQueue`, `ErrNilDispatcher`, `ErrNilJob`, `ErrInvalidJobType`, `ErrNilPool`, `ErrNilHandler`, `ErrNilRunner`, `ErrEmptyChain`, `ErrBatchNotFound`, `ErrNilBatchStore`.

---

## Licença

Licença MIT. Consulte o arquivo `LICENSE` na raiz do repositório.

