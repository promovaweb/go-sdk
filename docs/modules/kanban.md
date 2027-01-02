# Módulo `modules/kanban`

O módulo `github.com/promovaweb/go-sdk/modules/kanban` fornece quadros Kanban e pipelines de deals multi-tenant com colunas ordenadas, estágios com probabilidade, controle de limite WIP, filtros, resumo financeiro em centavos (`int64`) e movimentação atômica de cartões.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/kanban
```

- **Import path:** `github.com/promovaweb/go-sdk/modules/kanban`
- **Go:** `1.27+`
- **Dependências:** `github.com/promovaweb/go-sdk/core/identity`, `github.com/promovaweb/go-sdk/core/tenant`

---

## Visão Geral

O módulo desacopla as regras de negócio da persistência por meio da interface `Store`, oferecendo `MemoryStore` thread-safe para desenvolvimento e testes offline.

Principais garantias:

- **Fail-closed por tenant:** todos os métodos de `Service` exigem um tenant válido em `context.Context` via `tenant.FromContext`. Sem tenant, retornam `tenant.ErrMissingTenant`.
- **Isolamento estrito:** quadros, colunas e cartões de um tenant não são visíveis nem podem ser alterados por outro tenant.
- **Limite WIP:** colunas podem definir `WIPLimit > 0` (com `0` indicando sem limite). Tentativas de criar ou mover cartões para uma coluna cheia retornam `ErrWIPLimitReached`.
- **Reindexação consistente:** inserção de colunas, remoção de cartões e `MoveCard` (entre colunas ou na mesma coluna) mantêm as posições contíguas de `0` a `N-1`.
- **Pipelines de deals e forecast em centavos:** suporta múltiplos quadros por tenant (`ListBoards`), estágios (`StageOpen`, `StageWon`, `StageLost`) com `Probability` (`0..100`), valores em `ValueCents int64`, filtros (`FilterCards`), `MarkWon`/`MarkLost` e cálculo de `GetBoardSummary` sem ponto flutuante.

---

## Exemplo de Uso

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/promovaweb/go-sdk/modules/kanban"
	"github.com/promovaweb/go-sdk/core/tenant"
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

	view, err := svc.GetBoardView(ctx, board.ID)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Quadro %s com %d colunas\n", view.Board.Name, len(view.Columns))
}
```

---

## Referência Rápida

- **Tipos:** `Board`, `Column`, `StageKind` (`StageOpen`, `StageWon`, `StageLost`), `Card`, `CardFilter`, `ColumnSummary`, `BoardSummary`, `ColumnWithCards`, `BoardView`, `CreateBoardInput`, `AddColumnInput`, `CreateCardInput`, `UpdateCardInput`, `Store`, `MemoryStore`, `Service`, `Option`.
- **Funções:** `NewMemoryStore`, `NewService`, `WithClock`, `WithIDGenerator`, `WithActorMetadata`.
- **Operações em `Service`:** `CreateBoard`, `ListBoards`, `GetBoardView`, `GetBoardSummary`, `AddColumn`, `CreateCard`, `UpdateCard`, `DeleteCard`, `MoveCard`, `FilterCards`, `MarkWon`, `MarkLost`.
- **Erros:** `tenant.ErrMissingTenant`, `ErrNotFound`, `ErrInvalidInput`, `ErrWIPLimitReached`, `ErrBoardMismatch`.
