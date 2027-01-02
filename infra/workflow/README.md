# `workflow`: Motor de Workflows Sequenciais, Paralelos e Saga Rollback

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/workflow.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/infra/workflow)

O pacote `workflow` fornece um motor de orquestração de workflows sequenciais e paralelos construído **exclusivamente com a biblioteca padrão do Go** (zero dependências externas), com compensação automática em ordem reversa (padrão Saga), timeout por etapa, estado compartilhado seguro para concorrência e persistência de relatórios de execução.

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/workflow
```

- **Módulo:** `github.com/promovaweb/go-sdk/infra/workflow`
- **Versão mínima do Go:** `go 1.27`
- **Dependências externas:** nenhuma (apenas standard library).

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

## Exemplo 1: Fluxo Sequencial com Saga Rollback

Quando uma etapa falha, o motor executa automaticamente as funções `Compensate` das etapas concluídas anteriormente em ordem reversa (passo 2 e depois passo 1).

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/promovaweb/go-sdk/infra/workflow"
)

func main() {
	store := workflow.NewMemoryStateStore()
	engine := workflow.NewEngine(workflow.WithStore(store))

	def := workflow.New("order-checkout").
		Step(workflow.Step{
			Name:    "reserve-stock",
			Timeout: 5 * time.Second,
			Run: func(ctx context.Context, state *workflow.State) error {
				state.Set("reservation_id", "res_101")
				return nil
			},
			Compensate: func(ctx context.Context, state *workflow.State) error {
				// Libera o estoque reservado.
				state.Delete("reservation_id")
				return nil
			},
		}).
		Step(workflow.Step{
			Name: "charge-card",
			Run: func(ctx context.Context, state *workflow.State) error {
				state.Set("charge_id", "chg_202")
				return nil
			},
			Compensate: func(ctx context.Context, state *workflow.State) error {
				// Estorna a cobrança no cartão.
				state.Delete("charge_id")
				return nil
			},
		}).
		Step(workflow.Step{
			Name: "dispatch-shipping",
			Run: func(ctx context.Context, state *workflow.State) error {
				return errors.New("carrier unavailable")
			},
		})

	ctx := workflow.WithTenantID(context.Background(), "acme")
	report, err := engine.Execute(ctx, def, map[string]any{"order_id": "ord_42"})
	fmt.Printf("Status: %s | Erro: %v | Etapas: %d\n", report.Status, err, len(report.Steps))
}
```

---

## Exemplo 2: Etapas Paralelas com Rollback Parcial

Etapas agrupadas com `Parallel` executam concorrentemente com `sync.WaitGroup`. Se uma sub-etapa falhar, o contexto da etapa paralela é cancelado para interromper as irmãs e todas as sub-etapas já concluídas (assim como etapas anteriores) têm sua função `Compensate` executada em ordem reversa.

```go
def := workflow.New("onboarding").
	Step(workflow.Step{
		Name: "create-account",
		Run: func(ctx context.Context, state *workflow.State) error {
			state.Set("account_id", "acc_7")
			return nil
		},
		Compensate: func(ctx context.Context, state *workflow.State) error {
			state.Delete("account_id")
			return nil
		},
	}).
	Parallel("provision-resources",
		workflow.Step{
			Name: "create-bucket",
			Run: func(ctx context.Context, state *workflow.State) error {
				state.Set("bucket", "acme-assets")
				return nil
			},
			Compensate: func(ctx context.Context, state *workflow.State) error {
				state.Delete("bucket")
				return nil
			},
		},
		workflow.Step{
			Name: "send-welcome-email",
			Run: func(ctx context.Context, state *workflow.State) error {
				state.Set("email_sent", true)
				return nil
			},
		},
	)

report, err := engine.Execute(context.Background(), def, nil)
```

---

## Referência da API

### Status

- **`StatusPending`**: execução ainda não iniciada.
- **`StatusRunning`**: execução em andamento.
- **`StatusCompleted`**: execução concluída sem erros.
- **`StatusFailed`**: execução falhou sem compensações aplicadas.
- **`StatusCompensated`**: execução falhou e todas as compensações aplicáveis foram concluídas com sucesso.
- **`StatusCompensateFailed`**: execução falhou e pelo menos uma compensação retornou erro.

### Erros Sentinela

- **`ErrNotFound`**: relatório de execução não encontrado no `StateStore`.
- **`ErrNilDefinition`**: `Execute` recebeu uma definição `nil`.
- **`ErrEmptyWorkflow`**: `Execute` recebeu uma definição sem etapas.
- **`ErrInvalidStep`**: etapa sem `Name`, sem função `Run` ou estágio `Parallel` sem sub-etapas.

### Estado Compartilhado (`State`)

- **`NewState(initial map[string]any) *State`**: cria um container protegido por `sync.RWMutex` com cópia defensiva de `initial`.
- **`(s *State) Get(key string) (any, bool)`**: lê o valor associado à chave.
- **`(s *State) Set(key string, value any)`**: grava ou atualiza uma chave.
- **`(s *State) Delete(key string)`**: remove uma chave (no-op se inexistente).
- **`(s *State) Snapshot() map[string]any`**: retorna uma cópia rasa defensiva de todos os pares chave/valor.

### Definição e Etapas

- **`New(name string) *Definition`**: cria uma definição nomeada de workflow.
- **`(d *Definition) Name() string`**: retorna o nome do workflow.
- **`(d *Definition) Step(s Step) *Definition`**: adiciona uma etapa sequencial.
- **`(d *Definition) Parallel(name string, steps ...Step) *Definition`**: adiciona um estágio paralelo com sub-etapas executadas concorrentemente.
- **`Step`**: campos `Name string`, `Timeout time.Duration`, `Run func(ctx context.Context, state *State) error` e `Compensate func(ctx context.Context, state *State) error`.

### Relatórios e Contexto

- **`StepReport`**: campos `Name`, `Status`, `StartedAt`, `FinishedAt`, `Error` e `CompensationError`.
- **`ExecutionReport`**: campos `ID`, `WorkflowName`, `TenantID`, `Status`, `StartedAt`, `FinishedAt`, `Steps` e `Error`.
- **`WithTenantID(ctx context.Context, tenantID string) context.Context`**: associa um `TenantID` ao contexto para registro no `ExecutionReport`.
- **`TenantIDFromContext(ctx context.Context) string`**: recupera o `TenantID` do contexto.

### Persistência (`StateStore` e `MemoryStateStore`)

- **`StateStore`**: interface com `Save(ctx context.Context, report ExecutionReport) error` e `Get(ctx context.Context, id string) (ExecutionReport, error)`.
- **`NewMemoryStateStore() *MemoryStateStore`**: implementação em memória segura para concorrência com cópia defensiva dos relatórios.

### Motor (`Engine`)

- **`NewEngine(opts ...EngineOption) *Engine`**: cria o motor de execução.
- **`WithStore(store StateStore)`**: configura a persistência de relatórios durante e ao final da execução.
- **`WithIDGenerator(fn func() string)`**: substitui o gerador padrão de IDs de execução.
- **`(e *Engine) Execute(ctx context.Context, def *Definition, initial map[string]any) (ExecutionReport, error)`**: executa o workflow completo com controle de timeout, cancelamento e Saga rollback.

---

## Licença

Consulte o arquivo `LICENSE` na raiz do repositório.

