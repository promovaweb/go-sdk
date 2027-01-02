# `infra/workflow`

Motor de workflows sequenciais e paralelos com **compensação Saga** (`Compensate`) e persistência de estado plugável (`StateStore`). Escrito em Go puro para orquestrar processos de negócio confiáveis (onboarding, checkout, provisionamento).

## Visão Geral e Casos de Uso

Use `infra/workflow` quando você precisa de:

- Executar múltiplos passos em sequência garantindo *rollback* lógico (compensação) se um passo posterior falhar.
- Salvar checkpoints de execução em `StateStore` (em memória ou [`cloudflare`](workflow-cloudflare.md)).
- Combinar passos com `infra/mail`, `infra/storage`, `infra/queue` ou conectores de pagamento.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/workflow
```

Driver opcional:

```bash
go get github.com/promovaweb/go-sdk/infra/workflow/store/cloudflare
```

## Exemplos Completos de Código em Go

### 1. Workflow Saga com compensação automática

```go
package main

import (
	"context"
	"errors"
	"log"

	"github.com/promovaweb/go-sdk/infra/workflow"
)

func main() {
	ctx := context.Background()
	store := workflow.NewMemoryStore()
	engine := workflow.New(store)

	steps := []workflow.Step{
		{
			Name: "reserve_inventory",
			Run: func(ctx context.Context) error {
				log.Println("estoque reservado")
				return nil
			},
			Compensate: func(ctx context.Context) error {
				log.Println("estoque liberado (compensação)")
				return nil
			},
		},
		{
			Name: "charge_payment",
			Run: func(ctx context.Context) error {
				return errors.New("cartão recusado")
			},
		},
	}

	if err := engine.Run(ctx, "order-1001", steps); err != nil {
		log.Printf("workflow revertido: %v", err)
	}
}
```

## Referência Completa da API

- `Step`: `Name`, `Run func(context.Context) error`, `Compensate func(context.Context) error`.
- `StateStore`: contrato de persistência de checkpoints e status de execução.
- `NewMemoryStore()`: implementação em memória para testes offline.
- `New(store StateStore, opts ...Option)`: cria o motor de execução.

## Testes Offline

```bash
go test -race ./infra/workflow/...
```

## Links Relacionados

- Driver Cloudflare: [`workflow-cloudflare.md`](workflow-cloudflare.md)
- Jobs e Batches: [`jobs.md`](jobs.md)
- Código-fonte: [`infra/workflow`](../../infra/workflow/README.md)
