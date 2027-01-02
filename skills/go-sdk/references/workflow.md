# `workflow`

Módulo `github.com/promovaweb/go-sdk/infra/workflow` (Go 1.27, biblioteca padrão pura) que implementa um motor de workflows sequenciais e paralelos com compensação Saga em ordem reversa, timeout por etapa, estado compartilhado thread-safe e persistência de relatórios.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/workflow
```

Store distribuído opcional (submódulo):

- `github.com/promovaweb/go-sdk/infra/workflow/store/cloudflare`

## Quando usar e integrações

Use `infra/workflow` para orquestrar fluxos de negócio de múltiplos passos (onboarding, checkout, provisionamento) que exigem *rollback* lógico automático quando uma etapa falha.

- **`infra/storage`**: salve artefatos em uma etapa e remova em `Compensate`.
- **`infra/reports`**: gere PDFs dentro de um passo com timeout controlado.
- **`runtime/events`**: publique transições de status ou o resultado final do `ExecutionReport`.
- **`runtime/webhooks`**: dispare notificações outbound ao concluir ou compensar o workflow.

## Exemplo completo de uso

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/promovaweb/go-sdk/infra/workflow"
)

func main() {
	def := workflow.New("checkout").
		Step(workflow.Step{
			Name:    "reserve_inventory",
			Timeout: 5 * time.Second,
			Run: func(ctx context.Context, state *workflow.State) error {
				state.Set("reservation_id", "res-101")
				return nil
			},
			Compensate: func(ctx context.Context, state *workflow.State) error {
				id, _ := state.Get("reservation_id")
				fmt.Printf("compensando reserva: %v\n", id)
				return nil
			},
		}).
		Step(workflow.Step{
			Name:    "charge_payment",
			Timeout: 5 * time.Second,
			Run: func(ctx context.Context, state *workflow.State) error {
				return errors.New("pagamento recusado")
			},
		})

	store := workflow.NewMemoryStateStore()
	engine := workflow.NewEngine(workflow.WithStore(store))

	ctx := workflow.WithTenantID(context.Background(), "acme")
	report, err := engine.Execute(ctx, def, map[string]any{"order_id": "ord-1"})
	if err != nil {
		log.Printf("workflow encerrado com status=%s err=%v", report.Status, err)
	}
	fmt.Printf("tenant=%s steps=%d\n", report.TenantID, len(report.Steps))
}
```

## API principal

### Erros sentinela e status

- Erros: `ErrNotFound`, `ErrNilDefinition`, `ErrEmptyWorkflow`, `ErrInvalidStep`.
- `Status`:
  - `StatusPending`, `StatusRunning`, `StatusCompleted`
  - `StatusFailed`, `StatusCompensated`, `StatusCompensateFailed`

### Definição e etapas

- `New(name string) *Definition`:
  - `(d *Definition) Name() string`
  - `(d *Definition) Step(s Step) *Definition` — etapa sequencial.
  - `(d *Definition) Parallel(name string, steps ...Step) *Definition` — executa sub-etapas em paralelo (`sync.WaitGroup`), cancela irmãs em erro e compensa as já concluídas.
- `Step`: `{Name, Timeout, Run, Compensate}`
- `State` (thread-safe via `sync.RWMutex`):
  - `NewState(initial map[string]any) *State`
  - `Get(key string) (any, bool)`, `Set(key string, value any)`, `Delete(key string)`, `Snapshot() map[string]any`

### Motor e opções `With*`

- `NewEngine(opts ...EngineOption) *Engine`:
  - `WithStore(store StateStore) EngineOption`
  - `WithIDGenerator(fn func() string) EngineOption`
- `WithTenantID(ctx context.Context, tenantID string) context.Context` — preenche `ExecutionReport.TenantID`.
- `(e *Engine) Execute(ctx context.Context, def *Definition, initial map[string]any) (ExecutionReport, error)` — em falha ou cancelamento, executa `Compensate` em ordem reversa sob `context.WithoutCancel(ctx)`.

### Persistência (`StateStore`)

- `StateStore`:
  - `Save(ctx context.Context, report ExecutionReport) error`
  - `Get(ctx context.Context, id string) (ExecutionReport, error)`
- `NewMemoryStateStore() *MemoryStateStore` — implementação em memória thread-safe com cópia defensiva de `Steps`.

## Persistência e verificação

Sem migrations SQL próprias (persistência plugável via `StateStore`; `NewMemoryStateStore()` incluso).

```bash
cd infra/workflow && go test -race ./...
```

## Links

- README: https://github.com/promovaweb/go-sdk/blob/main/infra/workflow/README.md
- Guia completo: https://github.com/promovaweb/go-sdk/blob/main/docs/modules/workflow.md
