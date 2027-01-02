# Referência: `modules/kanban`

Quadros Kanban e pipelines de deals multi-tenant fail-closed, com múltiplos quadros por tenant, colunas ordenadas com `Probability` (`0..100`) e `StageKind`, limite WIP, filtros de cartões, forecast ponderado em centavos (`int64`) e movimentação atômica.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/modules/kanban
```

- **Pacote:** `kanban`
- **Dependências:** `core/identity`, `core/tenant`

## Quando usar e integrações

Use para quadros de tarefas operacionais, pipelines de vendas, suporte e implantação com isolamento estrito por tenant.

- **`modules/contacts`**: vincule cartões/deals ao `ContactID`.
- **`modules/comments`**: adicione comentários polimórficos com `Target{Type: "card", ID: card.ID}`.
- **`modules/tags`**: organize cartões com tags compartilhadas.

## Exemplo completo de uso

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/kanban"
)

func main() {
	svc := kanban.NewService(kanban.NewMemoryStore())
	ctx, err := tenant.WithTenant(context.Background(), "empresa-01")
	if err != nil {
		log.Fatal(err)
	}

	board, err := svc.CreateBoard(ctx, kanban.CreateBoardInput{Name: "Roadmap"})
	if err != nil {
		log.Fatal(err)
	}

	todo, err := svc.AddColumn(ctx, kanban.AddColumnInput{BoardID: board.ID, Name: "A Fazer", Position: 0})
	if err != nil {
		log.Fatal(err)
	}
	doing, err := svc.AddColumn(ctx, kanban.AddColumnInput{BoardID: board.ID, Name: "Em Progresso", Position: 1, WIPLimit: 2})
	if err != nil {
		log.Fatal(err)
	}

	card, err := svc.CreateCard(ctx, kanban.CreateCardInput{
		BoardID:  board.ID,
		ColumnID: todo.ID,
		Title:    "Publicar versão",
	})
	if err != nil {
		log.Fatal(err)
	}

	if _, err := svc.MoveCard(ctx, card.ID, doing.ID, 0); err != nil {
		log.Fatal(err)
	}

	summary, err := svc.GetBoardSummary(ctx, board.ID)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(board.Name, summary.CardCount, summary.WeightedValueCents)
}
```

## Principais tipos, opções e métodos

- **Entidades:**
  - `Board`: `ID`, `TenantID`, `Name`, `Description`, `Currency` (padrão `"BRL"`), `Kind` (`BoardKindDeals`/`BoardKindTasks`), `CreatedAt`, `UpdatedAt`.
  - `Column`: `ID`, `TenantID`, `BoardID`, `Name`, `Position`, `WIPLimit` (`0` = sem limite), `Probability` (`0..100`), `StageKind` (`StageOpen`, `StageWon`, `StageLost`).
  - `Card`: `ID`, `TenantID`, `BoardID`, `ColumnID`, `Title`, `Description`, `Position`, `OwnerID`, `AssigneeID`, `AssigneeIDs`, `ValueCents` (`int64`), `Currency`, `ContactID`, `Labels`, `Tags`, `Priority`, `DueAt`, `LostReason`, `ClosedAt`, `Metadata`, `CreatedAt`, `UpdatedAt`.
- **Views e filtros:** `CardFilter`, `BoardSummary`, `ColumnSummary`, `ColumnWithCards`, `BoardView`.
- **Inputs:** `CreateBoardInput`, `AddColumnInput`, `CreateCardInput`, `UpdateCardInput`.
- **Opções `Service`:** `WithClock`, `WithIDGenerator`, `WithActorMetadata`.
- **Opções `SQLStore`:** `WithPostgresPlaceholders()`.
- **Construtores:** `NewMemoryStore()`, `NewService(store, opts...)`.
- **Métodos de `Service` (fail-closed em `tenant.FromContext`):**
  - Quadros e colunas: `CreateBoard`, `ListBoards`, `GetBoardView`, `GetBoardSummary`, `AddColumn`.
  - Cartões: `CreateCard`, `UpdateCard`, `DeleteCard`, `MoveCard`, `FilterCards`.
  - Fechamento de deals: `MarkWon`, `MarkLost`.

## Erros sentinela

- `tenant.ErrMissingTenant`
- `ErrNotFound`, `ErrInvalidInput`, `ErrWIPLimitReached`, `ErrBoardMismatch`

## Migrations SQL & SQLStore

```go
migrator := db.NewMigrator(sqlDB, kanban.Migrations())
if err := migrator.Up(ctx); err != nil {
	return nil, err
}
store, err := kanban.NewSQLStore(sqlDB, kanban.WithPostgresPlaceholders())
if err != nil {
	return nil, err
}
svc := kanban.NewService(store)
```

Exportação para Laravel:

```bash
gosdk migrations export --modules kanban --format laravel
```

## Links diretos

- README: https://github.com/promovaweb/go-sdk/blob/main/modules/kanban/README.md
- Guia completo: https://github.com/promovaweb/go-sdk/blob/main/docs/modules/kanban.md
